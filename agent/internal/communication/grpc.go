package communication

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"

	"google.golang.org/grpc"

	"github.com/sambhavdwivediofficial/Hostd/agent/internal/docker"
	"github.com/sambhavdwivediofficial/Hostd/agent/internal/executor"
	"github.com/sambhavdwivediofficial/Hostd/agent/internal/monitoring"
	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

type Server struct {
	agentpb.UnimplementedAgentServiceServer

	cfg       *Config
	docker    *docker.Manager
	executor  *executor.Executor
	collector *monitoring.Collector
}

func NewServer(cfg *Config, dockerMgr *docker.Manager, exec *executor.Executor, collector *monitoring.Collector) *Server {
	return &Server{
		cfg:       cfg,
		docker:    dockerMgr,
		executor:  exec,
		collector: collector,
	}
}

func StartGRPCServer(cfg *Config, srv *Server) error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", cfg.GRPCPort, err)
	}

	grpcServer := grpc.NewServer(grpc.MaxRecvMsgSize(50 << 20))
	agentpb.RegisterAgentServiceServer(grpcServer, srv)

	return grpcServer.Serve(listener)
}

func (s *Server) Deploy(req *agentpb.DeployRequest, stream agentpb.AgentService_DeployServer) error {
	ctx := stream.Context()
	containerName := fmt.Sprintf("hostd-%s", req.DeploymentId)
	imageTag := fmt.Sprintf("hostd/%s:latest", req.DeploymentId)

	send := func(stage, message string, completed, success bool) error {
		return stream.Send(&agentpb.DeployStatus{
			DeploymentId: req.DeploymentId,
			Stage:        stage,
			Message:      message,
			Completed:    completed,
			Success:      success,
		})
	}

	workDir, err := os.MkdirTemp("", "hostd-build-*")
	if err != nil {
		_ = send("failed", err.Error(), true, false)
		return err
	}
	defer os.RemoveAll(workDir)

	if err := send("cloning", fmt.Sprintf("cloning %s", req.RepoUrl), false, false); err != nil {
		return err
	}

	cloneArgs := []string{"clone", "--depth", "1"}
	if req.GitRef != "" {
		cloneArgs = append(cloneArgs, "--branch", req.GitRef)
	}
	cloneArgs = append(cloneArgs, req.RepoUrl, workDir)

	cloneCmd := exec.CommandContext(ctx, "git", cloneArgs...)
	if output, err := cloneCmd.CombinedOutput(); err != nil {
		_ = send("failed", string(output), true, false)
		return err
	}

	if err := send("building", "building image", false, false); err != nil {
		return err
	}

	if err := s.docker.BuildImage(ctx, workDir, imageTag); err != nil {
		_ = send("failed", err.Error(), true, false)
		return err
	}

	if err := send("starting_container", "starting container", false, false); err != nil {
		return err
	}

	if existing, _ := s.docker.FindContainerByName(ctx, containerName); existing != "" {
		_ = s.docker.StopAndRemove(ctx, existing)
	}

	ports := map[string]string{}
	if req.HostPort > 0 && req.ContainerPort > 0 {
		ports[fmt.Sprintf("%d", req.HostPort)] = fmt.Sprintf("%d", req.ContainerPort)
	}

	containerID, err := s.docker.RunContainer(ctx, docker.ContainerSpec{
		Name:  containerName,
		Image: imageTag,
		Env:   req.Environment,
		Ports: ports,
	})
	if err != nil {
		_ = send("failed", err.Error(), true, false)
		return err
	}

	return send("completed", fmt.Sprintf("container %s is running", containerID), true, true)
}

func (s *Server) StreamLogs(req *agentpb.LogsRequest, stream agentpb.AgentService_StreamLogsServer) error {
	containerName := fmt.Sprintf("hostd-%s", req.DeploymentId)

	logs, err := s.docker.StreamLogs(stream.Context(), containerName, req.Follow)
	if err != nil {
		return err
	}
	defer logs.Close()

	buf := make([]byte, 4096)
	for {
		n, readErr := logs.Read(buf)
		if n > 0 {
			if sendErr := stream.Send(&agentpb.LogLine{Content: string(buf[:n])}); sendErr != nil {
				return sendErr
			}
		}
		if readErr != nil {
			return nil
		}
	}
}

func (s *Server) GetMetrics(ctx context.Context, req *agentpb.MetricsRequest) (*agentpb.MetricsResponse, error) {
	snapshot, err := s.collector.Collect()
	if err != nil {
		return nil, err
	}

	return &agentpb.MetricsResponse{
		CpuPercent:    snapshot.CPUPercent,
		MemoryPercent: snapshot.MemoryPercent,
		DiskPercent:   snapshot.DiskPercent,
		UptimeSeconds: int64(snapshot.UptimeSeconds),
	}, nil
}

func (s *Server) ExecuteCommand(ctx context.Context, req *agentpb.CommandRequest) (*agentpb.CommandResponse, error) {
	cmd := append([]string{req.Command}, req.Args...)

	result, err := s.executor.RunInContainer(ctx, req.ContainerId, cmd)
	if err != nil {
		return nil, err
	}

	return &agentpb.CommandResponse{
		ExitCode: int32(result.ExitCode),
		Stdout:   result.Stdout,
		Stderr:   result.Stderr,
	}, nil
}
