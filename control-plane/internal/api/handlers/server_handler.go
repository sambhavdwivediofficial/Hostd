package handlers

import (
	"encoding/json"
	"log"
	"net"
	"net/http"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
)

type ServerHandler struct {
	servers *services.ServerService
}

func NewServerHandler(servers *services.ServerService) *ServerHandler {
	return &ServerHandler{servers: servers}
}

type createServerRequest struct {
	Name string `json:"name"`
}

type createServerResponse struct {
	*models.Server
	SharedSecret string `json:"shared_secret"`
}

func (h *ServerHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	teamID := r.URL.Query().Get("team_id")
	if teamID == "" {
		writeError(w, http.StatusBadRequest, "team_id query parameter is required")
		return
	}

	isMember, err := h.servers.IsTeamMember(r.Context(), teamID, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !isMember {
		writeError(w, http.StatusForbidden, "not a member of this team")
		return
	}

	var req createServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	server, err := h.servers.Create(r.Context(), teamID, req.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, createServerResponse{
		Server:       server,
		SharedSecret: server.SharedSecret,
	})
}

func (h *ServerHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	teamID := r.URL.Query().Get("team_id")
	if teamID == "" {
		writeError(w, http.StatusBadRequest, "team_id query parameter is required")
		return
	}

	isMember, err := h.servers.IsTeamMember(r.Context(), teamID, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !isMember {
		writeError(w, http.StatusForbidden, "not a member of this team")
		return
	}

	servers, err := h.servers.ListByTeam(r.Context(), teamID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, servers)
}

type registerAgentRequest struct {
	ServerID     string `json:"server_id"`
	SharedSecret string `json:"shared_secret"`
	GRPCPort     int    `json:"grpc_port"`
}

func (h *ServerHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}

	if err := h.servers.Confirm(r.Context(), req.ServerID, req.SharedSecret, ip, req.GRPCPort); err != nil {
		log.Printf("agent registration failed for server_id=%s from %s: %v", req.ServerID, ip, err)
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "registered"})
}

func (h *ServerHandler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	serverID := r.PathValue("id")

	secret := bearerToken(r)
	if secret == "" {
		writeError(w, http.StatusUnauthorized, "missing shared secret")
		return
	}

	if err := h.servers.Heartbeat(r.Context(), serverID, secret); err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *ServerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id := r.PathValue("id")

	srv, err := h.servers.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	isMember, err := h.servers.IsTeamMember(r.Context(), srv.TeamID, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !isMember {
		writeError(w, http.StatusForbidden, "not a member of this team")
		return
	}

	if err := h.servers.Delete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
