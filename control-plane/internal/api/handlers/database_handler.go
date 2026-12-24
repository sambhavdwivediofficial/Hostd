package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
)

type DatabaseHandler struct {
	db *pgxpool.Pool
}

func NewDatabaseHandler(db *pgxpool.Pool) *DatabaseHandler {
	return &DatabaseHandler{db: db}
}

type createDatabaseRequest struct {
	TeamID   string `json:"team_id"`
	ServerID string `json:"server_id"`
	Name     string `json:"name"`
	Engine   string `json:"engine"`
}

func (h *DatabaseHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createDatabaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.TeamID == "" || req.ServerID == "" || req.Name == "" || req.Engine == "" {
		writeError(w, http.StatusBadRequest, "team_id, server_id, name and engine are required")
		return
	}

	id := uuid.NewString()
	_, err := h.db.Exec(r.Context(), `
		INSERT INTO databases (id, team_id, server_id, name, engine, status) VALUES ($1, $2, $3, $4, $5, 'provisioning')
	`, id, req.TeamID, req.ServerID, req.Name, req.Engine)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]string{
		"id":     id,
		"status": "provisioning",
		"note":   "record created; actual container provisioning needs a RunImage RPC on the agent, which does not exist yet (Deploy currently requires a git repository)",
	})
}

func (h *DatabaseHandler) List(w http.ResponseWriter, r *http.Request) {
	teamID := r.URL.Query().Get("team_id")
	if teamID == "" {
		writeError(w, http.StatusBadRequest, "team_id query parameter is required")
		return
	}

	rows, err := h.db.Query(r.Context(), `
		SELECT id, team_id, server_id, name, engine, status, created_at FROM databases WHERE team_id = $1 ORDER BY created_at DESC
	`, teamID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var databases []models.Database
	for rows.Next() {
		var d models.Database
		if err := rows.Scan(&d.ID, &d.TeamID, &d.ServerID, &d.Name, &d.Engine, &d.Status, &d.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		databases = append(databases, d)
	}

	writeJSON(w, http.StatusOK, databases)
}
