package deployment

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/docker"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/websocket"
	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

type Builder struct {
	deployments *services.DeploymentService
	servers     *services.ServerService
	hub         *websocket.Hub
}

func NewBuilder(deployments *services.DeploymentService, servers *services.ServerService, hub *websocket.Hub) *Builder {
	return &Builder{deployments: deployments, servers: servers, hub: hub}
}

func (b *Builder) Run(ctx context.Context, deploymentID string) {
	d, err := b.deployments.GetByID(ctx, deploymentID)
	if err != nil {
		log.Printf("builder: deployment %s not found: %v", deploymentID, err)
		return
	}

	address, err := b.servers.Address(ctx, d.ServerID)
	if err != nil {
		b.fail(ctx, d.ID, "failed to resolve server address: "+err.Error())
		return
	}

	agentConn, err := docker.Dial(address)
	if err != nil {
		b.fail(ctx, d.ID, "failed to connect to agent: "+err.Error())
		return
	}
	defer agentConn.Close()

	stream, err := agentConn.Deploy(ctx, &agentpb.DeployRequest{
		DeploymentId: d.ID,
		RepoUrl:      d.RepoURL,
		GitRef:       d.GitRef,
		BuildCommand: d.BuildCommand,
		Environment:  d.Environment,
	})
	if err != nil {
		b.fail(ctx, d.ID, "failed to start deployment: "+err.Error())
		return
	}

	for {
		status, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			b.fail(ctx, d.ID, "deployment stream error: "+err.Error())
			return
		}

		dbStatus := "deploying"
		if status.Success {
			dbStatus = "running"
		} else if status.Completed {
			dbStatus = "failed"
		}

		if err := b.deployments.UpdateStatus(ctx, d.ID, dbStatus, status.Stage, status.Message); err != nil {
			log.Printf("builder: failed to update deployment %s: %v", d.ID, err)
		}

		b.broadcast(d.ID, dbStatus, status.Stage, status.Message)

		if status.Completed {
			break
		}
	}
}

func (b *Builder) fail(ctx context.Context, deploymentID, message string) {
	if err := b.deployments.UpdateStatus(ctx, deploymentID, "failed", "failed", message); err != nil {
		log.Printf("builder: failed to record failure for %s: %v", deploymentID, err)
	}
	b.broadcast(deploymentID, "failed", "failed", message)
}

func (b *Builder) broadcast(deploymentID, status, stage, message string) {
	payload := fmt.Sprintf(`{"type":"deployment_status","deployment_id":%q,"status":%q,"stage":%q,"message":%q}`, deploymentID, status, stage, message)
	b.hub.Broadcast([]byte(payload))
}
