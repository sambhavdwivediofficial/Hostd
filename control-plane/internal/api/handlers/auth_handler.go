package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/mailer"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
)

type AuthHandler struct {
	db           *pgxpool.Pool
	tokens       *auth.TokenManager
	github       *auth.GitHubOAuth
	redis        *redis.Client
	mailer       *mailer.Mailer
	dashboardURL string
}

func NewAuthHandler(db *pgxpool.Pool, tokens *auth.TokenManager, githubOAuth *auth.GitHubOAuth, redisClient *redis.Client, dashboardURL string, mailSvc *mailer.Mailer) *AuthHandler {
	return &AuthHandler{db: db, tokens: tokens, github: githubOAuth, redis: redisClient, mailer: mailSvc, dashboardURL: dashboardURL}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type pendingRegistration struct {
	Email        string `json:"email"`
	Name         string `json:"name"`
	PasswordHash string `json:"password_hash"`
}

func (h *AuthHandler) RegisterStart(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" || req.Name == "" {
		writeError(w, http.StatusBadRequest, "email, password and name are required")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	var exists bool
	if err := h.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, req.Email).Scan(&exists); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "email already registered")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	pending := pendingRegistration{Email: req.Email, Name: req.Name, PasswordHash: string(hash)}
	payload, _ := json.Marshal(pending)

	pendingToken := generateState()
	if err := h.redis.Set(r.Context(), "pending_register:"+pendingToken, payload, 5*time.Minute).Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start registration")
		return
	}

	link := fmt.Sprintf("%s/api/v1/auth/register/confirm?token=%s", requestBaseURL(r), pendingToken)
	body := fmt.Sprintf("Confirm your HOSTD account:\n%s\n\nThis link expires in 5 minutes and can only be used once.", link)
	if err := h.mailer.Send(req.Email, "Confirm your HOSTD account", body); err != nil {
		log.Printf("registration confirmation email not sent (SMTP not configured?) — link for %s: %s", req.Email, link)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"pending_token": pendingToken, "expires_in": 300})
}

func (h *AuthHandler) RegisterConfirm(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		writeHTMLMessage(w, "Invalid link", "This confirmation link is invalid.")
		return
	}

	data, err := h.redis.Get(r.Context(), "pending_register:"+token).Result()
	if err != nil {
		writeHTMLMessage(w, "Link expired", "This confirmation link has expired or was already used. Please register again.")
		return
	}
	h.redis.Del(r.Context(), "pending_register:"+token)

	var pending pendingRegistration
	if err := json.Unmarshal([]byte(data), &pending); err != nil {
		writeHTMLMessage(w, "Something went wrong", "Please try registering again.")
		return
	}

	user := models.User{ID: uuid.NewString(), Email: pending.Email, Name: pending.Name}
	_, err = h.db.Exec(r.Context(), `
		INSERT INTO users (id, email, password_hash, name, email_verified) VALUES ($1, $2, $3, $4, true)
	`, user.ID, user.Email, pending.PasswordHash, user.Name)
	if err != nil {
		writeHTMLMessage(w, "Already registered", "This email is already registered. Please sign in instead.")
		return
	}

	h.createDefaultTeam(r.Context(), user.ID, user.Name)

	jwtToken, err := h.tokens.Generate(user.ID, user.Email)
	if err != nil {
		writeHTMLMessage(w, "Something went wrong", "Please try signing in.")
		return
	}

	h.redis.Set(r.Context(), "register_result:"+token, jwtToken, 2*time.Minute)
	writeHTMLMessage(w, "You're verified!", "You can close this tab and return to HOSTD — you'll be signed in automatically.")
}

func (h *AuthHandler) RegisterPoll(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		writeError(w, http.StatusBadRequest, "missing token")
		return
	}

	if jwtToken, err := h.redis.Get(r.Context(), "register_result:"+token).Result(); err == nil {
		h.redis.Del(r.Context(), "register_result:"+token)
		writeJSON(w, http.StatusOK, map[string]string{"status": "confirmed", "token": jwtToken})
		return
	}

	exists, err := h.redis.Exists(r.Context(), "pending_register:"+token).Result()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if exists == 0 {
		writeJSON(w, http.StatusOK, map[string]string{"status": "expired"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "pending"})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) LoginStart(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var user models.User
	err := h.db.QueryRow(r.Context(), `
		SELECT id, email, password_hash, name, email_verified, created_at FROM users WHERE email = $1
	`, req.Email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.EmailVerified, &user.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			writeError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if user.PasswordHash == "" {
		writeError(w, http.StatusUnauthorized, "this account was created with GitHub — use \"Continue with GitHub\" to sign in")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	pendingToken := generateState()
	if err := h.redis.Set(r.Context(), "pending_login:"+pendingToken, user.ID, 5*time.Minute).Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start login")
		return
	}

	link := fmt.Sprintf("%s/api/v1/auth/login/confirm?token=%s", requestBaseURL(r), pendingToken)
	body := fmt.Sprintf("Confirm your HOSTD sign-in:\n%s\n\nThis link expires in 5 minutes. If this wasn't you, ignore this email — your password is still safe.", link)
	if err := h.mailer.Send(user.Email, "Confirm your HOSTD sign-in", body); err != nil {
		log.Printf("login confirmation email not sent (SMTP not configured?) — link for %s: %s", user.Email, link)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"pending_token": pendingToken, "expires_in": 300})
}

func (h *AuthHandler) LoginConfirm(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		writeHTMLMessage(w, "Invalid link", "This sign-in link is invalid.")
		return
	}

	userID, err := h.redis.Get(r.Context(), "pending_login:"+token).Result()
	if err != nil {
		writeHTMLMessage(w, "Link expired", "This sign-in link has expired or was already used. Please sign in again.")
		return
	}
	h.redis.Del(r.Context(), "pending_login:"+token)

	var email string
	if err := h.db.QueryRow(r.Context(), `SELECT email FROM users WHERE id = $1`, userID).Scan(&email); err != nil {
		writeHTMLMessage(w, "Something went wrong", "Please try signing in again.")
		return
	}

	jwtToken, err := h.tokens.Generate(userID, email)
	if err != nil {
		writeHTMLMessage(w, "Something went wrong", "Please try signing in again.")
		return
	}

	h.redis.Set(r.Context(), "login_result:"+token, jwtToken, 2*time.Minute)
	writeHTMLMessage(w, "Signed in!", "You can close this tab and return to HOSTD.")
}

func (h *AuthHandler) LoginPoll(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		writeError(w, http.StatusBadRequest, "missing token")
		return
	}

	if jwtToken, err := h.redis.Get(r.Context(), "login_result:"+token).Result(); err == nil {
		h.redis.Del(r.Context(), "login_result:"+token)
		writeJSON(w, http.StatusOK, map[string]string{"status": "confirmed", "token": jwtToken})
		return
	}

	exists, err := h.redis.Exists(r.Context(), "pending_login:"+token).Result()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if exists == 0 {
		writeJSON(w, http.StatusOK, map[string]string{"status": "expired"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "pending"})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var user models.User
	err := h.db.QueryRow(r.Context(), `
		SELECT id, email, name, email_verified, created_at FROM users WHERE id = $1
	`, claims.UserID).Scan(&user.ID, &user.Email, &user.Name, &user.EmailVerified, &user.CreatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *AuthHandler) GitHubLogin(w http.ResponseWriter, r *http.Request) {
	state := generateState()

	if err := h.redis.Set(r.Context(), "oauth_state:"+state, "1", 10*time.Minute).Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start oauth flow")
		return
	}

	redirectURI := redirectURIFromRequest(r)
	http.Redirect(w, r, h.github.AuthorizeURL(redirectURI, state), http.StatusFound)
}

func (h *AuthHandler) GitHubCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" || state == "" {
		writeError(w, http.StatusBadRequest, "missing code or state")
		return
	}

	deleted, err := h.redis.Del(r.Context(), "oauth_state:"+state).Result()
	if err != nil || deleted == 0 {
		writeError(w, http.StatusBadRequest, "invalid or expired oauth state")
		return
	}

	redirectURI := redirectURIFromRequest(r)
	ghUser, err := h.github.HandleCallback(r.Context(), code, redirectURI)
	if err != nil {
		writeError(w, http.StatusBadGateway, "github authentication failed: "+err.Error())
		return
	}
	if ghUser.Email == "" {
		writeError(w, http.StatusBadRequest, "your github account has no public or verified email")
		return
	}

	user, err := h.findOrCreateGitHubUser(r.Context(), ghUser)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	token, err := h.tokens.Generate(user.ID, user.Email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	http.Redirect(w, r, h.dashboardURL+"/callback?token="+token, http.StatusFound)
}

func (h *AuthHandler) findOrCreateGitHubUser(ctx context.Context, ghUser *auth.GitHubUser) (*models.User, error) {
	var user models.User
	err := h.db.QueryRow(ctx, `
		SELECT id, email, name, created_at FROM users WHERE email = $1
	`, ghUser.Email).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt)
	if err == nil {
		return &user, nil
	}
	if err != pgx.ErrNoRows {
		return nil, err
	}

	name := ghUser.Name
	if name == "" {
		name = ghUser.Login
	}

	user = models.User{ID: uuid.NewString(), Email: ghUser.Email, Name: name}
	_, err = h.db.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, name, email_verified) VALUES ($1, $2, '', $3, true)
	`, user.ID, user.Email, user.Name)
	if err != nil {
		return nil, err
	}

	h.createDefaultTeam(ctx, user.ID, user.Name)

	return &user, nil
}

func (h *AuthHandler) createDefaultTeam(ctx context.Context, userID, name string) {
	teamID := uuid.NewString()
	if _, err := h.db.Exec(ctx, `
		INSERT INTO teams (id, name, owner_id) VALUES ($1, $2, $3)
	`, teamID, name+"'s Team", userID); err == nil {
		h.db.Exec(ctx, `
			INSERT INTO team_members (team_id, user_id, role) VALUES ($1, $2, 'owner')
		`, teamID, userID)
	}
}

func generateState() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}
	return scheme + "://" + r.Host
}

func redirectURIFromRequest(r *http.Request) string {
	return requestBaseURL(r) + "/api/v1/auth/github/callback"
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeHTMLMessage(w http.ResponseWriter, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html><html><head><title>%s</title><meta name="viewport" content="width=device-width, initial-scale=1"><style>body{background:#08090b;color:#fafafa;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;display:flex;align-items:center;justify-content:center;height:100vh;margin:0;text-align:center;padding:24px}div{max-width:420px}h1{font-size:20px}p{color:#a0a0ab;font-size:14px}</style></head><body><div><h1>%s</h1><p>%s</p></div></body></html>`, title, title, message)
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(header, "Bearer ")
}
