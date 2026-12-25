package deployment

import (
	"context"
	"fmt"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
)

type Rollback struct {
	deployments *services.DeploymentService
	builder     *Builder
}

func NewRollback(deployments *services.DeploymentService, builder *Builder) *Rollback {
	return &Rollback{deployments: deployments, builder: builder}
}

func (r *Rollback) Run(ctx context.Context, deploymentID string) (string, error) {
	current, err := r.deployments.GetByID(ctx, deploymentID)
	if err != nil {
		return "", err
	}

	previous, err := r.deployments.LastSuccessfulBefore(ctx, current.ServerID, current.ID)
	if err != nil {
		return "", fmt.Errorf("cannot rollback: %w", err)
	}

	hostPort, err := r.deployments.NextHostPort(ctx)
	if err != nil {
		return "", err
	}

	newDeployment, err := r.deployments.Create(ctx, previous.TeamID, previous.ServerID, previous.Kind, previous.RepoURL, previous.GitRef, previous.BuildCommand, previous.Environment, hostPort, previous.ContainerPort)
	if err != nil {
		return "", err
	}

	go r.builder.Run(context.Background(), newDeployment.ID)

	return newDeployment.ID, nil
}
