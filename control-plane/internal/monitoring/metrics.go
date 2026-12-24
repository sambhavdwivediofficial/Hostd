package monitoring

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

type Snapshot struct {
	CPUPercent    float64   `json:"cpu_percent"`
	MemoryPercent float64   `json:"memory_percent"`
	DiskPercent   float64   `json:"disk_percent"`
	UptimeSeconds int64     `json:"uptime_seconds"`
	CollectedAt   time.Time `json:"collected_at"`
}

func FromProto(m *agentpb.MetricsResponse) Snapshot {
	return Snapshot{
		CPUPercent:    m.CpuPercent,
		MemoryPercent: m.MemoryPercent,
		DiskPercent:   m.DiskPercent,
		UptimeSeconds: m.UptimeSeconds,
		CollectedAt:   time.Now(),
	}
}

func Cache(ctx context.Context, redisClient *redis.Client, serverID string, snapshot Snapshot) error {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("metrics:%s", serverID)
	return redisClient.Set(ctx, key, data, 5*time.Minute).Err()
}

func LastCached(ctx context.Context, redisClient *redis.Client, serverID string) (*Snapshot, error) {
	key := fmt.Sprintf("metrics:%s", serverID)
	data, err := redisClient.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}

	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, err
	}

	return &snapshot, nil
}
