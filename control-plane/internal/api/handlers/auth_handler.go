package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
)

type AuthHandler struct {
	db           *pgxpool.Pool
	tokens       *auth.TokenManager
	github       *auth.GitHubOAuth
	redis        *redis.Client
	dashboardURL string
}

func NewAuthHandler(db *pgxpool.Pool, tokens *auth.TokenManager, githubOAuth *auth.GitHubOAuth, redisClient *redis.Client, dashboardURL string) *AuthHandler {
	return &AuthHandler{db: db, tokens: tokens, github: githubOAuth, redis: redisClient, dashboardURL: dashboardURL}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type authResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" || req.Name == "" {
		writeError(w, http.StatusBadRequest, "email, password and name are required")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	user := models.User{ID: uuid.NewString(), Email: req.Email, Name: req.Name}

	_, err = h.db.Exec(r.Context(), `
		INSERT INTO users (id, email, password_hash, name) VALUES ($1, $2, $3, $4)
	`, user.ID, user.Email, string(hash), user.Name)
	if err != nil {
		writeError(w, http.StatusConflict, "email already registered")
		return
	}

	h.createDefaultTeam(r.Context(), user.ID, user.Name)

	token, err := h.tokens.Generate(user.ID, user.Email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	writeJSON(w, http.StatusCreated, authResponse{Token: token, User: user})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var user models.User
	err := h.db.QueryRow(r.Context(), `
		SELECT id, email, password_hash, name, created_at FROM users WHERE email = $1
	`, req.Email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.CreatedAt)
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

	token, err := h.tokens.Generate(user.ID, user.Email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	user.PasswordHash = ""
	writeJSON(w, http.StatusOK, authResponse{Token: token, User: user})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var user models.User
	err := h.db.QueryRow(r.Context(), `
		SELECT id, email, name, created_at FROM users WHERE id = $1
	`, claims.UserID).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt)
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
		INSERT INTO users (id, email, password_hash, name) VALUES ($1, $2, '', $3)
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

func redirectURIFromRequest(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}
	return scheme + "://" + r.Host + "/api/v1/auth/github/callback"
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(header, "Bearer ")
}
