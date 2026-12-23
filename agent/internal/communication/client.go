package communication

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ServerID         string `yaml:"server_id"`
	GRPCPort         int    `yaml:"grpc_port"`
	ControlPlaneURL  string `yaml:"control_plane_url"`
	SharedSecret     string `yaml:"shared_secret"`
	LogLevel         string `yaml:"log_level"`
	DockerSocket     string `yaml:"docker_socket"`
	HeartbeatSeconds int    `yaml:"heartbeat_interval_seconds"`
}

func LoadConfig(path string) (*Config, error) {
	cfg := &Config{
		GRPCPort:         9090,
		LogLevel:         "info",
		HeartbeatSeconds: 15,
	}

	data, err := os.ReadFile(path)
	if err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config: %w", err)
		}
	}

	if v := os.Getenv("AGENT_GRPC_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.GRPCPort = port
		}
	}
	if v := os.Getenv("AGENT_SHARED_SECRET"); v != "" {
		cfg.SharedSecret = v
	}
	if v := os.Getenv("CONTROL_PLANE_URL"); v != "" {
		cfg.ControlPlaneURL = v
	}
	if v := os.Getenv("AGENT_SERVER_ID"); v != "" {
		cfg.ServerID = v
	}

	if cfg.ControlPlaneURL == "" {
		return nil, fmt.Errorf("control plane url is not configured")
	}
	if cfg.SharedSecret == "" {
		return nil, fmt.Errorf("agent shared secret is not configured")
	}

	return cfg, nil
}

type RegistrationClient struct {
	cfg        *Config
	httpClient *http.Client
}

func NewRegistrationClient(cfg *Config) *RegistrationClient {
	return &RegistrationClient{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type registerPayload struct {
	ServerID     string `json:"server_id"`
	SharedSecret string `json:"shared_secret"`
	GRPCPort     int    `json:"grpc_port"`
}

func (r *RegistrationClient) Register(ctx context.Context) error {
	payload := registerPayload{
		ServerID:     r.cfg.ServerID,
		SharedSecret: r.cfg.SharedSecret,
		GRPCPort:     r.cfg.GRPCPort,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/api/v1/servers/register", r.cfg.ControlPlaneURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("registration request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("registration rejected with status %d", resp.StatusCode)
	}

	return nil
}

func (r *RegistrationClient) Heartbeat(ctx context.Context) error {
	url := fmt.Sprintf("%s/api/v1/servers/%s/heartbeat", r.cfg.ControlPlaneURL, r.cfg.ServerID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", r.cfg.SharedSecret))

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("heartbeat rejected with status %d", resp.StatusCode)
	}

	return nil
}

func (r *RegistrationClient) StartHeartbeatLoop(ctx context.Context) {
	interval := time.Duration(r.cfg.HeartbeatSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = r.Heartbeat(ctx)
		}
	}
}
