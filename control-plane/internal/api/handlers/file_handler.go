package handlers

import (
	"bufio"
	"fmt"
	"mime"
	"net/http"
	gopath "path"
	"strconv"
	"strings"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/docker"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

type FileHandler struct {
	deployments *services.DeploymentService
	servers     *services.ServerService
}

func NewFileHandler(deployments *services.DeploymentService, servers *services.ServerService) *FileHandler {
	return &FileHandler{deployments: deployments, servers: servers}
}

type fileEntry struct {
	Name        string `json:"name"`
	IsDir       bool   `json:"is_dir"`
	Size        int64  `json:"size"`
	Permissions string `json:"permissions"`
}

func (h *FileHandler) containerTarget(r *http.Request, deploymentID string) (string, string, error) {
	d, err := h.deployments.GetByID(r.Context(), deploymentID)
	if err != nil {
		return "", "", err
	}
	address, err := h.servers.Address(r.Context(), d.ServerID)
	if err != nil {
		return "", "", err
	}
	return address, fmt.Sprintf("hostd-%s", d.ID), nil
}

func parseLsOutput(output string) []fileEntry {
	var entries []fileEntry
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "total") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}
		name := strings.Join(fields[8:], " ")
		if name == "." || name == ".." {
			continue
		}
		size, _ := strconv.ParseInt(fields[4], 10, 64)
		entries = append(entries, fileEntry{
			Name:        name,
			IsDir:       strings.HasPrefix(fields[0], "d"),
			Size:        size,
			Permissions: fields[0],
		})
	}
	return entries
}

func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	deploymentID := r.PathValue("id")
	dirPath := r.URL.Query().Get("path")
	if dirPath == "" {
		dirPath = "/usr/share/nginx/html"
	}
	dirPath = gopath.Clean(dirPath)

	address, containerName, err := h.containerTarget(r, deploymentID)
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
		ContainerId: containerName,
		Command:     "ls",
		Args:        []string{"-la", dirPath},
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp.ExitCode != 0 {
		writeError(w, http.StatusNotFound, strings.TrimSpace(resp.Stderr))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"path":    dirPath,
		"entries": parseLsOutput(resp.Stdout),
	})
}

func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
	deploymentID := r.PathValue("id")
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		writeError(w, http.StatusBadRequest, "path query parameter is required")
		return
	}
	filePath = gopath.Clean(filePath)

	address, containerName, err := h.containerTarget(r, deploymentID)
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
		ContainerId: containerName,
		Command:     "cat",
		Args:        []string{filePath},
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp.ExitCode != 0 {
		writeError(w, http.StatusNotFound, strings.TrimSpace(resp.Stderr))
		return
	}

	contentType := mime.TypeByExtension(gopath.Ext(filePath))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, gopath.Base(filePath)))
	w.Write([]byte(resp.Stdout))
}

func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "file upload needs a stdin-capable exec path on the agent that hasn't been built yet — list and download already work")
}
