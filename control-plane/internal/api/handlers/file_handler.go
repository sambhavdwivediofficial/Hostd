package handlers

import "net/http"

type FileHandler struct{}

func NewFileHandler() *FileHandler {
	return &FileHandler{}
}

func (h *FileHandler) notImplemented(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "file management requires a file-transfer RPC on the agent that has not been built yet")
}

func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	h.notImplemented(w, r)
}

func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	h.notImplemented(w, r)
}

func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
	h.notImplemented(w, r)
}
