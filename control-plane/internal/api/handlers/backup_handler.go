package handlers

import (
	"io"
	"net/http"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
)

type BackupHandler struct {
	backups *services.BackupService
}

func NewBackupHandler(backups *services.BackupService) *BackupHandler {
	return &BackupHandler{backups: backups}
}

func (h *BackupHandler) Create(w http.ResponseWriter, r *http.Request) {
	deploymentID := r.PathValue("id")

	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read backup payload")
		return
	}

	backup, err := h.backups.Create(r.Context(), deploymentID, data)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, backup)
}

func (h *BackupHandler) List(w http.ResponseWriter, r *http.Request) {
	deploymentID := r.PathValue("id")

	backups, err := h.backups.ListByDeployment(r.Context(), deploymentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, backups)
}
