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
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/validate"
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
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Name = strings.TrimSpace(req.Name)

	if req.Email == "" || req.Password == "" || req.Name == "" {
		writeError(w, http.StatusBadRequest, "email, password and name are required")
		return
	}
	if !validate.IsEmail(req.Email) {
		writeError(w, http.StatusBadRequest, "please enter a valid email address")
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
	err = h.mailer.SendAction(mailer.EmailAction{
		To:           req.Email,
		Subject:      "Confirm your HOSTD account",
		Heading:      "Confirm your account",
		Body:         "You're almost set up. Click below to confirm your email and finish creating your HOSTD account.",
		ActionLabel:  "Sign up",
		ActionURL:    link,
		ValidityText: "5 minutes",
	})
	if err != nil {
		log.Printf("registration email to %s failed: %v", req.Email, err)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"pending_token": pendingToken, "expires_in": 300})
}

func (h *AuthHandler) RegisterConfirm(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.NotFound(w, r)
		return
	}

	data, err := h.redis.Get(r.Context(), "pending_register:"+token).Result()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h.redis.Del(r.Context(), "pending_register:"+token)

	var pending pendingRegistration
	if err := json.Unmarshal([]byte(data), &pending); err != nil {
		http.NotFound(w, r)
		return
	}

	user := models.User{ID: uuid.NewString(), Email: pending.Email, Name: pending.Name}
	_, err = h.db.Exec(r.Context(), `
		INSERT INTO users (id, email, password_hash, name, email_verified) VALUES ($1, $2, $3, $4, true)
	`, user.ID, user.Email, pending.PasswordHash, user.Name)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	h.createDefaultTeam(r.Context(), user.ID, user.Name)

	jwtToken, err := h.tokens.Generate(user.ID, user.Email)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	h.redis.Set(r.Context(), "register_result:"+token, jwtToken, 2*time.Minute)
	writeSuccessPage(w, "You're verified!", "You can close this tab and return to HOSTD — you'll be signed in automatically.")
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
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if !validate.IsEmail(req.Email) || req.Password == "" {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	var user models.User
	var bannedUntil *time.Time
	err := h.db.QueryRow(r.Context(), `
		SELECT id, email, password_hash, name, email_verified, created_at, banned_until FROM users WHERE email = $1
	`, req.Email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.EmailVerified, &user.CreatedAt, &bannedUntil)
	if err != nil {
		if err == pgx.ErrNoRows {
			writeError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if bannedUntil != nil && time.Now().Before(*bannedUntil) {
		remaining := time.Until(*bannedUntil).Round(time.Minute)
		writeError(w, http.StatusForbidden, fmt.Sprintf("this account is temporarily locked for %s due to too many sign-in attempts", remaining))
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

	attemptsKey := "login_attempts:" + user.ID
	count, err := h.redis.Incr(r.Context(), attemptsKey).Result()
	if err == nil && count == 1 {
		h.redis.Expire(r.Context(), attemptsKey, 24*time.Hour)
	}
	if count > 4 {
		banUntil := time.Now().Add(24 * time.Hour)
		h.db.Exec(r.Context(), `UPDATE users SET banned_until = $1 WHERE id = $2`, banUntil, user.ID)
		writeError(w, http.StatusForbidden, "too many sign-in attempts — this account is locked for 24 hours")
		return
	}

	pendingToken := generateState()
	if err := h.redis.Set(r.Context(), "pending_login:"+pendingToken, user.ID, 5*time.Minute).Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start login")
		return
	}

	link := fmt.Sprintf("%s/api/v1/auth/login/confirm?token=%s", requestBaseURL(r), pendingToken)
	err = h.mailer.SendAction(mailer.EmailAction{
		To:           user.Email,
		Subject:      "Confirm your HOSTD sign-in",
		Heading:      "Confirm sign-in",
		Body:         "Click below to confirm it's you and sign in to HOSTD. If this wasn't you, you can safely ignore this email.",
		ActionLabel:  "Sign in",
		ActionURL:    link,
		ValidityText: "5 minutes",
	})
	if err != nil {
		log.Printf("login email to %s failed: %v", user.Email, err)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"pending_token": pendingToken, "expires_in": 300})
}

func (h *AuthHandler) LoginConfirm(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.NotFound(w, r)
		return
	}

	userID, err := h.redis.Get(r.Context(), "pending_login:"+token).Result()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h.redis.Del(r.Context(), "pending_login:"+token)

	var email string
	if err := h.db.QueryRow(r.Context(), `SELECT email FROM users WHERE id = $1`, userID).Scan(&email); err != nil {
		http.NotFound(w, r)
		return
	}

	jwtToken, err := h.tokens.Generate(userID, email)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	h.redis.Set(r.Context(), "login_result:"+token, jwtToken, 2*time.Minute)
	writeSuccessPage(w, "Signed in!", "You can close this tab and return to HOSTD.")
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

func writeSuccessPage(w http.ResponseWriter, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html><html><head><title>%s</title><meta name="viewport" content="width=device-width, initial-scale=1"><style>
html,body{margin:0;padding:0;height:100%%;overflow:hidden;background:#08090b;color:#fafafa;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif}
.wrap{height:100vh;display:flex;align-items:center;justify-content:center;text-align:center;padding:24px;box-sizing:border-box}
.wrap div{max-width:420px}
h1{font-size:20px;margin:0 0 10px 0}
p{color:#a0a0ab;font-size:14px;margin:0}
</style></head><body><div class="wrap"><div><h1>%s</h1><p>%s</p></div></div></body></html>`, title, title, message)
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(header, "Bearer ")
}
