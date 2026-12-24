package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/docker"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

type TerminalHandler struct {
	servers *services.ServerService
}

func NewTerminalHandler(servers *services.ServerService) *TerminalHandler {
	return &TerminalHandler{servers: servers}
}

type execRequest struct {
	ContainerID string   `json:"container_id"`
	Command     string   `json:"command"`
	Args        []string `json:"args"`
}

func (h *TerminalHandler) Execute(w http.ResponseWriter, r *http.Request) {
	serverID := r.PathValue("id")

	var req execRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.ContainerID == "" || req.Command == "" {
		writeError(w, http.StatusBadRequest, "container_id and command are required")
		return
	}

	address, err := h.servers.Address(r.Context(), serverID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	agentConn, err := docker.Dial(address)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer agentConn.Close()

	resp, err := agentConn.ExecuteCommand(r.Context(), &agentpb.CommandRequest{
		ContainerId: req.ContainerID,
		Command:     req.Command,
		Args:        req.Args,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
