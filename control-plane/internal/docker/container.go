package docker

import (
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

func BuildDeployRequest(d *models.Deployment) *agentpb.DeployRequest {
	return &agentpb.DeployRequest{
		DeploymentId: d.ID,
		RepoUrl:      d.RepoURL,
		GitRef:       d.GitRef,
		BuildCommand: d.BuildCommand,
		Environment:  d.Environment,
	}
}
