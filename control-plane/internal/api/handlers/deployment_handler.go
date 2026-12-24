package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/deployment"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/docker"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

type DeploymentHandler struct {
	deployments *services.DeploymentService
	servers     *services.ServerService
	builder     *deployment.Builder
	rollback    *deployment.Rollback
}

func NewDeploymentHandler(deployments *services.DeploymentService, servers *services.ServerService, builder *deployment.Builder, rollback *deployment.Rollback) *DeploymentHandler {
	return &DeploymentHandler{deployments: deployments, servers: servers, builder: builder, rollback: rollback}
}

type createDeploymentRequest struct {
	ServerID     string            `json:"server_id"`
	RepoURL      string            `json:"repo_url"`
	GitRef       string            `json:"git_ref"`
	BuildCommand string            `json:"build_command"`
	Environment  map[string]string `json:"environment"`
}

func (h *DeploymentHandler) Create(w http.ResponseWriter, r *http.Request) {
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

	var req createDeploymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.ServerID == "" || req.RepoURL == "" {
		writeError(w, http.StatusBadRequest, "server_id and repo_url are required")
		return
	}

	if req.GitRef == "" {
		req.GitRef = "main"
	}

	d, err := h.deployments.Create(r.Context(), teamID, req.ServerID, req.RepoURL, req.GitRef, req.BuildCommand, req.Environment)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	go h.builder.Run(context.Background(), d.ID)

	writeJSON(w, http.StatusAccepted, d)
}

func (h *DeploymentHandler) List(w http.ResponseWriter, r *http.Request) {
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

	deployments, err := h.deployments.ListByTeam(r.Context(), teamID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, deployments)
}

func (h *DeploymentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	d, err := h.deployments.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, d)
}

func (h *DeploymentHandler) Logs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	d, err := h.deployments.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	address, err := h.servers.Address(r.Context(), d.ServerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	agentConn, err := docker.Dial(address)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer agentConn.Close()

	stream, err := agentConn.StreamLogs(r.Context(), &agentpb.LogsRequest{DeploymentId: id, Follow: true})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	flusher, _ := w.(http.Flusher)

	for {
		line, err := stream.Recv()
		if err == io.EOF {
			return
		}
		if err != nil {
			return
		}

		w.Write([]byte(line.Content))
		if flusher != nil {
			flusher.Flush()
		}
	}
}

func (h *DeploymentHandler) Rollback(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	newID, err := h.rollback.Run(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]string{"deployment_id": newID})
}
