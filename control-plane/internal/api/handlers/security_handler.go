package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SecurityHandler struct {
	db *pgxpool.Pool
}

func NewSecurityHandler(db *pgxpool.Pool) *SecurityHandler {
	return &SecurityHandler{db: db}
}

func LogAudit(ctx context.Context, db *pgxpool.Pool, userID, teamID, action, resource string, metadata map[string]interface{}) {
	metaJSON, err := json.Marshal(metadata)
	if err != nil {
		metaJSON = []byte("{}")
	}
	db.Exec(ctx, `
		INSERT INTO audit_logs (user_id, team_id, action, resource, metadata) VALUES ($1, $2, $3, $4, $5)
	`, userID, teamID, action, resource, metaJSON)
}

type auditEntry struct {
	ID        string                 `json:"id"`
	UserID    *string                `json:"user_id"`
	TeamID    *string                `json:"team_id"`
	Action    string                 `json:"action"`
	Resource  string                 `json:"resource"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time              `json:"created_at"`
}

func (h *SecurityHandler) AuditLogs(w http.ResponseWriter, r *http.Request) {
	teamID := r.URL.Query().Get("team_id")
	if teamID == "" {
		writeError(w, http.StatusBadRequest, "team_id query parameter is required")
		return
	}

	rows, err := h.db.Query(r.Context(), `
		SELECT id, user_id, team_id, action, resource, metadata, created_at
		FROM audit_logs WHERE team_id = $1 ORDER BY created_at DESC LIMIT 100
	`, teamID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var entries []auditEntry
	for rows.Next() {
		var e auditEntry
		var metaJSON []byte
		if err := rows.Scan(&e.ID, &e.UserID, &e.TeamID, &e.Action, &e.Resource, &metaJSON, &e.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		json.Unmarshal(metaJSON, &e.Metadata)
		entries = append(entries, e)
	}

	writeJSON(w, http.StatusOK, entries)
}
