package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/api"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/config"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/database"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/mailer"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/deployment"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	ws "github.com/sambhavdwivediofficial/Hostd/control-plane/internal/websocket"
)

func loadDotEnvIfPresent(paths ...string) {
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			continue
		}

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			val = strings.Trim(strings.TrimSpace(val), `"'`)

			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, val)
			}
		}
		if err := scanner.Err(); err != nil {
			log.Printf("failed reading %s: %v", path, err)
		}
		_ = f.Close()
		return
	}
}


func enableCORS(dashboardURL string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := origin == dashboardURL || origin == "http://localhost:3000" || origin == "http://127.0.0.1:3000"
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	loadDotEnvIfPresent("../.env", ".env")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx := context.Background()

	db, err := database.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(ctx, db, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	redisClient, err := database.NewRedis(ctx, cfg.RedisURL)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer redisClient.Close()

	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTExpiry)

	hub := ws.NewHub()
	go hub.Run()

	serverSvc := services.NewServerService(db)
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if err := serverSvc.MarkStaleOffline(context.Background(), 45); err != nil {
				log.Printf("sweeper: failed to mark stale servers offline: %v", err)
			}
		}
	}()
	deploymentSvc := services.NewDeploymentService(db)
	domainSvc := services.NewDomainService(db)
	sslSvc := services.NewSSLService(cfg.CaddyAdminAPI)
	backupSvc := services.NewBackupService(db, cfg.S3Endpoint, cfg.S3Region, cfg.S3AccessKey, cfg.S3SecretKey, cfg.S3Bucket)

	builder := deployment.NewBuilder(deploymentSvc, serverSvc, domainSvc, sslSvc, hub, cfg.AppsDomain)
	rollback := deployment.NewRollback(deploymentSvc, builder)
	mailerSvc := mailer.NewMailer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword)

	router := api.NewRouter(&api.Dependencies{
		DB:                  db,
		Redis:               redisClient,
		Tokens:              tokenManager,
		Hub:                 hub,
		ServerSvc:           serverSvc,
		DeploymentSvc:       deploymentSvc,
		DomainSvc:           domainSvc,
		SSLSvc:              sslSvc,
		BackupSvc:           backupSvc,
		Builder:             builder,
		Rollback:            rollback,
		GitHubWebhookSecret: cfg.GitHubWebhookSecret,
		GitHubClientID:      cfg.GitHubClientID,
		GitHubClientSecret:  cfg.GitHubClientSecret,
		Mailer:              mailerSvc,
		DashboardURL:        cfg.DashboardURL,
	})

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	server := &http.Server{
		Addr:         addr,
		Handler:      enableCORS(cfg.DashboardURL, router),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0,
	}

	log.Printf("HOSTD Control Plane listening on %s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
