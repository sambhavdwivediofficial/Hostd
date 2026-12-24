package handlers

import (
	"net/http"

	"github.com/redis/go-redis/v9"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/docker"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/monitoring"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

type MonitoringHandler struct {
	servers *services.ServerService
	redis   *redis.Client
}

func NewMonitoringHandler(servers *services.ServerService, redisClient *redis.Client) *MonitoringHandler {
	return &MonitoringHandler{servers: servers, redis: redisClient}
}

func (h *MonitoringHandler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	serverID := r.PathValue("id")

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

	resp, err := agentConn.GetMetrics(r.Context(), &agentpb.MetricsRequest{ServerId: serverID})
	if err != nil {
		if cached, cacheErr := monitoring.LastCached(r.Context(), h.redis, serverID); cacheErr == nil {
			writeJSON(w, http.StatusOK, cached)
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	snapshot := monitoring.FromProto(resp)
	_ = monitoring.Cache(r.Context(), h.redis, serverID, snapshot)

	writeJSON(w, http.StatusOK, snapshot)
}
