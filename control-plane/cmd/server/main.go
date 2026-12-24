package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/api"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/config"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/database"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/deployment"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	ws "github.com/sambhavdwivediofficial/Hostd/control-plane/internal/websocket"
)

func main() {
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
	deploymentSvc := services.NewDeploymentService(db)
	domainSvc := services.NewDomainService(db)
	sslSvc := services.NewSSLService(cfg.CaddyAdminAPI)
	backupSvc := services.NewBackupService(db, cfg.S3Endpoint, cfg.S3Region, cfg.S3AccessKey, cfg.S3SecretKey, cfg.S3Bucket)

	builder := deployment.NewBuilder(deploymentSvc, serverSvc, hub)
	rollback := deployment.NewRollback(deploymentSvc, builder)

	router := api.NewRouter(&api.Dependencies{
		DB:            db,
		Redis:         redisClient,
		Tokens:        tokenManager,
		Hub:           hub,
		ServerSvc:     serverSvc,
		DeploymentSvc: deploymentSvc,
		DomainSvc:     domainSvc,
		SSLSvc:        sslSvc,
		BackupSvc:     backupSvc,
		Builder:       builder,
		Rollback:      rollback,
	})

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0,
	}

	log.Printf("HOSTD Control Plane listening on %s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
