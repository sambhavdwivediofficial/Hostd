package docker

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

type AgentClient struct {
	conn   *grpc.ClientConn
	client agentpb.AgentServiceClient
}

func Dial(address string) (*AgentClient, error) {
	conn, err := grpc.NewClient(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallSendMsgSize(50<<20),
			grpc.MaxCallRecvMsgSize(50<<20),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to dial agent at %s: %w", address, err)
	}

	return &AgentClient{
		conn:   conn,
		client: agentpb.NewAgentServiceClient(conn),
	}, nil
}

func (a *AgentClient) Close() error {
	return a.conn.Close()
}

func (a *AgentClient) Deploy(ctx context.Context, req *agentpb.DeployRequest) (agentpb.AgentService_DeployClient, error) {
	return a.client.Deploy(ctx, req)
}

func (a *AgentClient) DeployStatic(ctx context.Context, req *agentpb.DeployStaticRequest) (agentpb.AgentService_DeployStaticClient, error) {
	return a.client.DeployStatic(ctx, req)
}

func (a *AgentClient) StreamLogs(ctx context.Context, req *agentpb.LogsRequest) (agentpb.AgentService_StreamLogsClient, error) {
	return a.client.StreamLogs(ctx, req)
}

func (a *AgentClient) GetMetrics(ctx context.Context, req *agentpb.MetricsRequest) (*agentpb.MetricsResponse, error) {
	return a.client.GetMetrics(ctx, req)
}

func (a *AgentClient) ExecuteCommand(ctx context.Context, req *agentpb.CommandRequest) (*agentpb.CommandResponse, error) {
	return a.client.ExecuteCommand(ctx, req)
}
