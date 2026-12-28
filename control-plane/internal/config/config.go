package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Host                string
	Port                int
	DashboardURL        string
	AppsDomain          string
	DatabaseURL         string
	RedisURL            string
	JWTSecret           string
	JWTExpiry           time.Duration
	AgentSharedSecret   string
	CaddyAdminAPI       string
	GitHubClientID      string
	GitHubClientSecret  string
	GitHubWebhookSecret string
	SMTPHost            string
	SMTPPort            string
	SMTPUser            string
	SMTPPassword        string
	S3Endpoint          string
	S3Region            string
	S3AccessKey         string
	S3SecretKey         string
	S3Bucket            string
}

func Load() (*Config, error) {
	cfg := &Config{
		Host:         envOr("CONTROL_PLANE_HOST", "0.0.0.0"),
		Port:         envIntOr("CONTROL_PLANE_PORT", 8080),
		DashboardURL: envOr("DASHBOARD_URL", "http://localhost:3000"),
		AppsDomain:   os.Getenv("APPS_DOMAIN"),
	}

	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not configured")
	}

	cfg.RedisURL = os.Getenv("REDIS_URL")
	if cfg.RedisURL == "" {
		return nil, fmt.Errorf("REDIS_URL is not configured")
	}

	cfg.JWTSecret = os.Getenv("JWT_SECRET")
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is not configured")
	}

	cfg.JWTExpiry = envDurationOr("JWT_EXPIRY", 24*time.Hour)
	cfg.AgentSharedSecret = os.Getenv("AGENT_SHARED_SECRET")
	cfg.CaddyAdminAPI = envOr("CADDY_ADMIN_API", "http://caddy:2019")
	cfg.GitHubClientID = os.Getenv("GITHUB_OAUTH_CLIENT_ID")
	cfg.GitHubClientSecret = os.Getenv("GITHUB_OAUTH_CLIENT_SECRET")
	cfg.GitHubWebhookSecret = os.Getenv("GITHUB_WEBHOOK_SECRET")
	cfg.SMTPHost = os.Getenv("SMTP_HOST")
	cfg.SMTPPort = envOr("SMTP_PORT", "587")
	cfg.SMTPUser = os.Getenv("SMTP_USER")
	cfg.SMTPPassword = os.Getenv("SMTP_PASSWORD")
	cfg.S3Endpoint = os.Getenv("S3_ENDPOINT")
	cfg.S3Region = os.Getenv("S3_REGION")
	cfg.S3AccessKey = os.Getenv("S3_ACCESS_KEY")
	cfg.S3SecretKey = os.Getenv("S3_SECRET_KEY")
	cfg.S3Bucket = os.Getenv("S3_BUCKET")

	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envDurationOr(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
