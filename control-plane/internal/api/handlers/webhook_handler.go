package handlers

import (
	"context"
	"net/http"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/deployment"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/webhook"
)

type WebhookHandler struct {
	deployments  *services.DeploymentService
	builder      *deployment.Builder
	githubSecret string
}

func NewWebhookHandler(deployments *services.DeploymentService, builder *deployment.Builder, githubSecret string) *WebhookHandler {
	return &WebhookHandler{deployments: deployments, builder: builder, githubSecret: githubSecret}
}

func (h *WebhookHandler) GitHub(w http.ResponseWriter, r *http.Request) {
	event, body, err := webhook.ParsePushEvent(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if h.githubSecret != "" {
		signature := r.Header.Get("X-Hub-Signature-256")
		if !webhook.VerifySignature(h.githubSecret, body, signature) {
			writeError(w, http.StatusUnauthorized, "invalid webhook signature")
			return
		}
	}

	branch := webhook.BranchFromRef(event.Ref)
	repoURL := event.Repository.CloneURL
	if repoURL == "" {
		repoURL = event.Repository.HTMLURL
	}
	if repoURL == "" {
		writeError(w, http.StatusBadRequest, "no repository url in payload")
		return
	}

	targets, err := h.deployments.LatestByRepo(r.Context(), repoURL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	triggered := 0
	for _, d := range targets {
		if d.GitRef != "" && d.GitRef != branch {
			continue
		}

		newDeployment, err := h.deployments.Create(r.Context(), d.TeamID, d.ServerID, "git", d.RepoURL, d.GitRef, d.BuildCommand, d.Environment, d.HostPort, d.ContainerPort)
		if err != nil {
			continue
		}

		go h.builder.Run(context.Background(), newDeployment.ID)
		triggered++
	}

	writeJSON(w, http.StatusOK, map[string]int{"deployments_triggered": triggered})
}
