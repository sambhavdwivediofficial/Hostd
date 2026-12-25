package main

import (
	"bufio"
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/sambhavdwivediofficial/Hostd/agent/internal/communication"
	"github.com/sambhavdwivediofficial/Hostd/agent/internal/docker"
	"github.com/sambhavdwivediofficial/Hostd/agent/internal/executor"
	"github.com/sambhavdwivediofficial/Hostd/agent/internal/monitoring"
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

func main() {
	loadDotEnvIfPresent("../.env", ".env")

	cfg, err := communication.LoadConfig("config/agent.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	dockerManager, err := docker.NewManager()
	if err != nil {
		log.Fatalf("failed to initialize docker manager: %v", err)
	}
	defer dockerManager.Close()

	cmdExecutor := executor.NewExecutor(dockerManager.Client())
	collector := monitoring.NewCollector()

	server := communication.NewServer(cfg, dockerManager, cmdExecutor, collector)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		log.Printf("HOSTD Agent gRPC server listening on port %d", cfg.GRPCPort)
		if err := communication.StartGRPCServer(cfg, server); err != nil {
			log.Fatalf("grpc server stopped: %v", err)
		}
	}()

	regClient := communication.NewRegistrationClient(cfg)
	if err := regClient.Register(ctx); err != nil {
		log.Printf("initial registration failed: %v", err)
	}
	go regClient.StartHeartbeatLoop(ctx)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down HOSTD Agent")
}
