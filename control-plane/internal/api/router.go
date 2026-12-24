package api

import (
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/api/handlers"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/deployment"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	ws "github.com/sambhavdwivediofficial/Hostd/control-plane/internal/websocket"
)

type Dependencies struct {
	DB            *pgxpool.Pool
	Tokens        *auth.TokenManager
	Hub           *ws.Hub
	ServerSvc     *services.ServerService
	DeploymentSvc *services.DeploymentService
	Builder       *deployment.Builder
	Rollback      *deployment.Rollback
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func NewRouter(deps *Dependencies) http.Handler {
	mux := http.NewServeMux()

	authHandler := handlers.NewAuthHandler(deps.DB, deps.Tokens)
	serverHandler := handlers.NewServerHandler(deps.ServerSvc)
	deploymentHandler := handlers.NewDeploymentHandler(deps.DeploymentSvc, deps.ServerSvc, deps.Builder, deps.Rollback)

	requireAuth := auth.Middleware(deps.Tokens)

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.Handle("GET /api/v1/auth/me", requireAuth(http.HandlerFunc(authHandler.Me)))

	mux.HandleFunc("POST /api/v1/servers/register", serverHandler.Register)
	mux.HandleFunc("POST /api/v1/servers/{id}/heartbeat", serverHandler.Heartbeat)
	mux.Handle("POST /api/v1/servers", requireAuth(http.HandlerFunc(serverHandler.Create)))
	mux.Handle("GET /api/v1/servers", requireAuth(http.HandlerFunc(serverHandler.List)))

	mux.Handle("POST /api/v1/deployments", requireAuth(http.HandlerFunc(deploymentHandler.Create)))
	mux.Handle("GET /api/v1/deployments", requireAuth(http.HandlerFunc(deploymentHandler.List)))
	mux.Handle("GET /api/v1/deployments/{id}", requireAuth(http.HandlerFunc(deploymentHandler.Get)))
	mux.Handle("GET /api/v1/deployments/{id}/logs", requireAuth(http.HandlerFunc(deploymentHandler.Logs)))
	mux.Handle("POST /api/v1/deployments/{id}/rollback", requireAuth(http.HandlerFunc(deploymentHandler.Rollback)))

	mux.HandleFunc("GET /api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if _, err := deps.Tokens.Verify(token); err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		client := ws.NewClient(deps.Hub, conn)
		deps.Hub.Register(client)

		go client.WritePump()
		go client.ReadPump()
	})

	return mux
}
