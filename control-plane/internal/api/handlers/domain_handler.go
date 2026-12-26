package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/domain"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
)

type DomainHandler struct {
	domains     *services.DomainService
	deployments *services.DeploymentService
	servers     *services.ServerService
	ssl         *services.SSLService
}

func NewDomainHandler(domains *services.DomainService, deployments *services.DeploymentService, servers *services.ServerService, sslSvc *services.SSLService) *DomainHandler {
	return &DomainHandler{domains: domains, deployments: deployments, servers: servers, ssl: sslSvc}
}

type createDomainRequest struct {
	DeploymentID string `json:"deployment_id"`
	Hostname     string `json:"hostname"`
	Upstream     string `json:"upstream"`
}

func (h *DomainHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createDomainRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.DeploymentID == "" || req.Hostname == "" || req.Upstream == "" {
		writeError(w, http.StatusBadRequest, "deployment_id, hostname and upstream are required")
		return
	}

	d, err := h.domains.Create(r.Context(), req.DeploymentID, req.Hostname)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := h.ssl.AddSite(r.Context(), d.ID, req.Hostname, req.Upstream); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("domain saved but caddy configuration failed: %v", err))
		return
	}

	writeJSON(w, http.StatusCreated, d)
}

func (h *DomainHandler) List(w http.ResponseWriter, r *http.Request) {
	deploymentID := r.URL.Query().Get("deployment_id")
	if deploymentID == "" {
		writeError(w, http.StatusBadRequest, "deployment_id query parameter is required")
		return
	}

	domains, err := h.domains.ListByDeployment(r.Context(), deploymentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, domains)
}

func (h *DomainHandler) Verify(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	d, err := h.domains.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	dep, err := h.deployments.GetByID(r.Context(), d.DeploymentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	srv, err := h.servers.GetByID(r.Context(), dep.ServerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	verified, err := domain.VerifyPointsTo(d.Hostname, srv.IPAddress)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := h.domains.MarkVerified(r.Context(), id, verified); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"verified": verified})
}

func (h *DomainHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.ssl.RemoveSite(r.Context(), id); err != nil {
		log.Printf("domain delete: caddy removal failed for %s (continuing anyway): %v", id, err)
	}

	if err := h.domains.Delete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
