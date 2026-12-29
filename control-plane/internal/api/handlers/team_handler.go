package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/mailer"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/team"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/validate"
)

type TeamHandler struct {
	db     *pgxpool.Pool
	mailer *mailer.Mailer
}

func NewTeamHandler(db *pgxpool.Pool, mailSvc *mailer.Mailer) *TeamHandler {
	return &TeamHandler{db: db, mailer: mailSvc}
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
	if !validate.IsEmail(req.Email) {
		writeError(w, http.StatusBadRequest, "please enter a valid email address")
		return
	}
	if req.Role == "" {
		req.Role = team.RoleMember
	}

	var alreadyMember bool
	h.db.QueryRow(r.Context(), `
		SELECT EXISTS(SELECT 1 FROM team_members tm JOIN users u ON u.id = tm.user_id WHERE tm.team_id = $1 AND u.email = $2)
	`, teamID, req.Email).Scan(&alreadyMember)
	if alreadyMember {
		writeError(w, http.StatusConflict, "this person is already on the team")
		return
	}

	inviteToken := generateInviteToken()
	_, err = h.db.Exec(r.Context(), `
		INSERT INTO team_invites (team_id, email, role, token, invited_by) VALUES ($1, $2, $3, $4, $5)
	`, teamID, req.Email, req.Role, inviteToken, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var teamName string
	h.db.QueryRow(r.Context(), `SELECT name FROM teams WHERE id = $1`, teamID).Scan(&teamName)

	link := fmt.Sprintf("%s/api/v1/teams/invites/accept?token=%s", requestBaseURL(r), inviteToken)
	sendErr := h.mailer.SendAction(mailer.EmailAction{
		To:            req.Email,
		Subject:       fmt.Sprintf("You've been invited to join %s on HOSTD", teamName),
		Heading:       "You're invited",
		Body:          fmt.Sprintf("You've been invited to join %s on HOSTD. You'll need a HOSTD account with this email address to accept.", teamName),
		ActionLabel:   "Accept invite",
		ActionURL:     link,
		ExpiryMinutes: 4320,
	})
	if sendErr != nil {
		log.Printf("invite email to %s failed: %v", req.Email, sendErr)
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "invited"})
}

func (h *TeamHandler) AcceptInvite(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.NotFound(w, r)
		return
	}

	var teamID, email, role string
	err := h.db.QueryRow(r.Context(), `
		SELECT team_id, email, role FROM team_invites
		WHERE token = $1 AND status = 'pending' AND expires_at > now()
	`, token).Scan(&teamID, &email, &role)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	var userID string
	err = h.db.QueryRow(r.Context(), `SELECT id FROM users WHERE email = $1`, email).Scan(&userID)
	if err != nil {
		if err == pgx.ErrNoRows {
			writeSuccessPage(w, "Create your account first", "This invite is for "+email+". Create a HOSTD account with that email, then open this link again.")
			return
		}
		http.NotFound(w, r)
		return
	}

	_, err = h.db.Exec(r.Context(), `
		INSERT INTO team_members (team_id, user_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (team_id, user_id) DO NOTHING
	`, teamID, userID, role)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	h.db.Exec(r.Context(), `UPDATE team_invites SET status = 'accepted', accepted_at = now() WHERE token = $1`, token)

	writeSuccessPage(w, "You're in!", "You've joined the team. You can close this tab and return to HOSTD.")
}

type memberView struct {
	UserID   string    `json:"user_id"`
	Email    string    `json:"email"`
	Name     string    `json:"name"`
	Role     string    `json:"role"`
	Status   string    `json:"status"`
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

	var members []memberView
	for rows.Next() {
		var m memberView
		if err := rows.Scan(&m.UserID, &m.Email, &m.Name, &m.Role, &m.JoinedAt); err != nil {
			rows.Close()
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		m.Status = "active"
		members = append(members, m)
	}
	rows.Close()

	inviteRows, err := h.db.Query(r.Context(), `
		SELECT email, role, created_at FROM team_invites WHERE team_id = $1 AND status = 'pending' AND expires_at > now()
	`, teamID)
	if err == nil {
		for inviteRows.Next() {
			var email, role string
			var createdAt time.Time
			if err := inviteRows.Scan(&email, &role, &createdAt); err == nil {
				members = append(members, memberView{Email: email, Name: email, Role: role, Status: "pending", JoinedAt: createdAt})
			}
		}
		inviteRows.Close()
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

func (h *TeamHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	rows, err := h.db.Query(r.Context(), `
		SELECT t.id, t.name, t.owner_id, t.created_at
		FROM teams t JOIN team_members tm ON tm.team_id = t.id
		WHERE tm.user_id = $1
		ORDER BY t.created_at ASC
	`, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var teams []models.Team
	for rows.Next() {
		var t models.Team
		if err := rows.Scan(&t.ID, &t.Name, &t.OwnerID, &t.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		teams = append(teams, t)
	}

	writeJSON(w, http.StatusOK, teams)
}

func generateInviteToken() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}
