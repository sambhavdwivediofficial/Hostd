package deployment

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"strings"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/docker"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/websocket"
	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

type Builder struct {
	deployments *services.DeploymentService
	servers     *services.ServerService
	domains     *services.DomainService
	ssl         *services.SSLService
	hub         *websocket.Hub
	appsDomain  string
}

func NewBuilder(deployments *services.DeploymentService, servers *services.ServerService, domains *services.DomainService, sslSvc *services.SSLService, hub *websocket.Hub, appsDomain string) *Builder {
	return &Builder{
		deployments: deployments,
		servers:     servers,
		domains:     domains,
		ssl:         sslSvc,
		hub:         hub,
		appsDomain:  appsDomain,
	}
}

type statusStream interface {
	Recv() (*agentpb.DeployStatus, error)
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
		DeploymentId:  d.ID,
		RepoUrl:       d.RepoURL,
		GitRef:        d.GitRef,
		BuildCommand:  d.BuildCommand,
		Environment:   d.Environment,
		HostPort:      int32(d.HostPort),
		ContainerPort: int32(d.ContainerPort),
	})
	if err != nil {
		b.fail(ctx, d.ID, "failed to start deployment: "+err.Error())
		return
	}

	b.consume(ctx, d, stream)
}

func (b *Builder) RunStatic(ctx context.Context, deploymentID string, archive []byte) {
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

	stream, err := agentConn.DeployStatic(ctx, &agentpb.DeployStaticRequest{
		DeploymentId: d.ID,
		Archive:      archive,
		HostPort:     int32(d.HostPort),
	})
	if err != nil {
		b.fail(ctx, d.ID, "failed to start deployment: "+err.Error())
		return
	}

	b.consume(ctx, d, stream)
}

func (b *Builder) consume(ctx context.Context, d *models.Deployment, stream statusStream) {
	for {
		status, err := stream.Recv()
		if err == io.EOF {
			return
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
			if status.Success {
				b.autoDomain(ctx, d)
			}
			return
		}
	}
}

func (b *Builder) autoDomain(ctx context.Context, d *models.Deployment) {
	if b.appsDomain == "" {
		return
	}

	existing, _ := b.domains.ListByDeployment(ctx, d.ID)
	if len(existing) > 0 {
		return
	}

	srv, err := b.servers.GetByID(ctx, d.ServerID)
	if err != nil {
		log.Printf("builder: failed to resolve server for auto domain: %v", err)
		return
	}

	if isLoopbackOrEmpty(srv.IPAddress) {
		log.Printf("builder: skipping auto domain for %s — server %q is local (not reachable from the internet)", d.ID, srv.Name)
		return
	}

	hostname := fmt.Sprintf("app-%s.%s", d.ID[:8], b.appsDomain)

	domain, err := b.domains.Create(ctx, d.ID, hostname)
	if err != nil {
		log.Printf("builder: failed to auto-create domain for %s: %v", d.ID, err)
		return
	}

	upstream := services.FormatAddress(srv.IPAddress, d.HostPort)

	if err := b.ssl.AddSite(ctx, domain.ID, hostname, upstream); err != nil {
		log.Printf("builder: failed to configure caddy for %s: %v", d.ID, err)
	}
}

func isLoopbackOrEmpty(ip string) bool {
	if ip == "" {
		return true
	}
	parsed := net.ParseIP(strings.Trim(ip, "[]"))
	if parsed == nil {
		return false
	}
	return parsed.IsLoopback()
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
