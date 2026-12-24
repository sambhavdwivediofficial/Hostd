package handlers

import (
	"net/http"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
)

type SSLHandler struct {
	domains *services.DomainService
	ssl     *services.SSLService
}

func NewSSLHandler(domains *services.DomainService, sslSvc *services.SSLService) *SSLHandler {
	return &SSLHandler{domains: domains, ssl: sslSvc}
}

func (h *SSLHandler) Status(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	d, err := h.domains.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	status := h.ssl.Status(d.Hostname)

	sslStatus := "pending"
	if status.Valid {
		sslStatus = "active"
	} else if status.Error != "" {
		sslStatus = "error"
	}

	if err := h.domains.UpdateSSLStatus(r.Context(), id, sslStatus); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, status)
}
