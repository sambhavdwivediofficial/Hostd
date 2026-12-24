package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/team"
)

type TeamHandler struct {
	db *pgxpool.Pool
}

func NewTeamHandler(db *pgxpool.Pool) *TeamHandler {
	return &TeamHandler{db: db}
}

type inviteMemberRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

func (h *TeamHandler) InviteMember(w http.ResponseWriter, r *http.Request) {
	teamID := r.PathValue("id")

	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var callerRole string
	err := h.db.QueryRow(r.Context(), `SELECT role FROM team_members WHERE team_id = $1 AND user_id = $2`, teamID, claims.UserID).Scan(&callerRole)
	if err != nil || !team.HasAtLeast(callerRole, team.RoleAdmin) {
		writeError(w, http.StatusForbidden, "only team admins can invite members")
		return
	}

	var req inviteMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Role == "" {
		req.Role = team.RoleMember
	}

	var userID string
	err = h.db.QueryRow(r.Context(), `SELECT id FROM users WHERE email = $1`, req.Email).Scan(&userID)
	if err != nil {
		if err == pgx.ErrNoRows {
			writeError(w, http.StatusNotFound, "no user found with that email")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	_, err = h.db.Exec(r.Context(), `
		INSERT INTO team_members (team_id, user_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (team_id, user_id) DO UPDATE SET role = $3
	`, teamID, userID, req.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "added"})
}

type memberView struct {
	UserID   string    `json:"user_id"`
	Email    string    `json:"email"`
	Name     string    `json:"name"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

func (h *TeamHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	teamID := r.PathValue("id")

	rows, err := h.db.Query(r.Context(), `
		SELECT u.id, u.email, u.name, tm.role, tm.joined_at
		FROM team_members tm JOIN users u ON u.id = tm.user_id
		WHERE tm.team_id = $1
	`, teamID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var members []memberView
	for rows.Next() {
		var m memberView
		if err := rows.Scan(&m.UserID, &m.Email, &m.Name, &m.Role, &m.JoinedAt); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		members = append(members, m)
	}

	writeJSON(w, http.StatusOK, members)
}

func (h *TeamHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	teamID := r.PathValue("id")
	userID := r.PathValue("user_id")

	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var callerRole string
	err := h.db.QueryRow(r.Context(), `SELECT role FROM team_members WHERE team_id = $1 AND user_id = $2`, teamID, claims.UserID).Scan(&callerRole)
	if err != nil || !team.HasAtLeast(callerRole, team.RoleAdmin) {
		writeError(w, http.StatusForbidden, "only team admins can remove members")
		return
	}

	_, err = h.db.Exec(r.Context(), `DELETE FROM team_members WHERE team_id = $1 AND user_id = $2`, teamID, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}
