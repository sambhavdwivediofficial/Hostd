package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/mailer"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/team"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/validate"
)

const maxTeamMembers = 20

type TeamHandler struct {
	db           *pgxpool.Pool
	mailer       *mailer.Mailer
	dashboardURL string
}

func NewTeamHandler(db *pgxpool.Pool, mailSvc *mailer.Mailer, dashboardURL string) *TeamHandler {
	return &TeamHandler{db: db, mailer: mailSvc, dashboardURL: dashboardURL}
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

	var memberCount int
	if err := h.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM team_members WHERE team_id = $1`, teamID).Scan(&memberCount); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var pendingCount int
	h.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM team_invites WHERE team_id = $1 AND status = 'pending' AND expires_at > now()`, teamID).Scan(&pendingCount)
	if memberCount+pendingCount >= maxTeamMembers {
		writeError(w, http.StatusForbidden, fmt.Sprintf("this team has reached the maximum of %d members", maxTeamMembers))
		return
	}

	var req inviteMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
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

	h.db.Exec(r.Context(), `
		UPDATE team_invites SET status = 'superseded' WHERE team_id = $1 AND email = $2 AND status = 'pending'
	`, teamID, req.Email)

	inviteToken := generateInviteToken()
	_, err = h.db.Exec(r.Context(), `
		INSERT INTO team_invites (team_id, email, role, token, invited_by, expires_at)
		VALUES ($1, $2, $3, $4, $5, now() + interval '10 hours')
	`, teamID, req.Email, req.Role, inviteToken, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var teamName string
	h.db.QueryRow(r.Context(), `SELECT name FROM teams WHERE id = $1`, teamID).Scan(&teamName)

	link := fmt.Sprintf("%s/invite?token=%s", h.dashboardURL, inviteToken)
	sendErr := h.mailer.SendAction(mailer.EmailAction{
		To:           req.Email,
		Subject:      fmt.Sprintf("You've been invited to join %s on HOSTD", teamName),
		Heading:      "You're invited",
		Body:         fmt.Sprintf("You've been invited to join %s on HOSTD. You'll need a HOSTD account with this email address to accept.", teamName),
		ActionLabel:  "Accept invite",
		ActionURL:    link,
		ValidityText: "10 hours",
		ShowGIF:      true,
	})
	if sendErr != nil {
		log.Printf("invite email to %s failed: %v", req.Email, sendErr)
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "invited"})
}

type inviteInfoResponse struct {
	Valid         bool   `json:"valid"`
	Expired       bool   `json:"expired"`
	Email         string `json:"email,omitempty"`
	TeamName      string `json:"team_name,omitempty"`
	AccountExists bool   `json:"account_exists"`
}

func (h *TeamHandler) InviteInfo(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		writeJSON(w, http.StatusOK, inviteInfoResponse{Valid: false})
		return
	}

	var email, teamName string
	var expiresAt time.Time
	err := h.db.QueryRow(r.Context(), `
		SELECT ti.email, t.name, ti.expires_at
		FROM team_invites ti JOIN teams t ON t.id = ti.team_id
		WHERE ti.token = $1 AND ti.status = 'pending'
	`, token).Scan(&email, &teamName, &expiresAt)
	if err != nil {
		writeJSON(w, http.StatusOK, inviteInfoResponse{Valid: false})
		return
	}

	if time.Now().After(expiresAt) {
		writeJSON(w, http.StatusOK, inviteInfoResponse{Valid: false, Expired: true})
		return
	}

	var exists bool
	h.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)

	writeJSON(w, http.StatusOK, inviteInfoResponse{Valid: true, Email: email, TeamName: teamName, AccountExists: exists})
}

type acceptInviteRequest struct {
	Token string `json:"token"`
}

func (h *TeamHandler) AcceptInvite(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req acceptInviteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Token == "" {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var teamID, email, role string
	var expiresAt time.Time
	err := h.db.QueryRow(r.Context(), `
		SELECT team_id, email, role, expires_at FROM team_invites WHERE token = $1 AND status = 'pending'
	`, req.Token).Scan(&teamID, &email, &role, &expiresAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "this invite link is invalid or has already been used")
		return
	}

	if time.Now().After(expiresAt) {
		writeError(w, http.StatusGone, "this invite has expired — ask your admin to resend it")
		return
	}

	if !strings.EqualFold(email, claims.Email) {
		writeError(w, http.StatusForbidden, "this invite was sent to a different email address")
		return
	}

	var memberCount int
	h.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM team_members WHERE team_id = $1`, teamID).Scan(&memberCount)
	if memberCount >= maxTeamMembers {
		writeError(w, http.StatusForbidden, fmt.Sprintf("this team has reached the maximum of %d members", maxTeamMembers))
		return
	}

	_, err = h.db.Exec(r.Context(), `
		INSERT INTO team_members (team_id, user_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (team_id, user_id) DO NOTHING
	`, teamID, claims.UserID, role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.db.Exec(r.Context(), `UPDATE team_invites SET status = 'accepted', accepted_at = now() WHERE team_id = $1 AND email = $2 AND status = 'pending'`, teamID, email)

	writeJSON(w, http.StatusOK, map[string]string{"status": "accepted", "team_id": teamID})
}

type memberView struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	SendCount int       `json:"send_count,omitempty"`
	JoinedAt  time.Time `json:"joined_at"`
}

func displayRole(role string) string {
	if role == team.RoleOwner {
		return "admin"
	}
	return role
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
		var rawRole string
		if err := rows.Scan(&m.UserID, &m.Email, &m.Name, &rawRole, &m.JoinedAt); err != nil {
			rows.Close()
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		m.Role = displayRole(rawRole)
		m.Status = "active"
		members = append(members, m)
	}
	rows.Close()

	inviteRows, err := h.db.Query(r.Context(), `
		SELECT email, role, expires_at, send_count FROM (
			SELECT email, role, expires_at,
				COUNT(*) OVER (PARTITION BY email) AS send_count,
				ROW_NUMBER() OVER (PARTITION BY email ORDER BY created_at DESC) AS rn
			FROM team_invites
			WHERE team_id = $1 AND status IN ('pending', 'superseded')
		) t WHERE rn = 1
	`, teamID)
	if err == nil {
		for inviteRows.Next() {
			var email, role string
			var expiresAt time.Time
			var sendCount int
			if err := inviteRows.Scan(&email, &role, &expiresAt, &sendCount); err == nil {
				status := "pending"
				if time.Now().After(expiresAt) {
					status = "expired"
				}
				members = append(members, memberView{
					Email:     email,
					Name:      email,
					Role:      displayRole(role),
					Status:    status,
					SendCount: sendCount,
					JoinedAt:  expiresAt,
				})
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
