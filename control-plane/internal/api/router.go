package api

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/api/handlers"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/auth"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/deployment"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/mailer"
	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/services"
	ws "github.com/sambhavdwivediofficial/Hostd/control-plane/internal/websocket"
)

type Dependencies struct {
	DB                  *pgxpool.Pool
	Redis               *redis.Client
	Tokens              *auth.TokenManager
	Hub                 *ws.Hub
	ServerSvc           *services.ServerService
	DeploymentSvc       *services.DeploymentService
	DomainSvc           *services.DomainService
	SSLSvc              *services.SSLService
	BackupSvc           *services.BackupService
	Builder             *deployment.Builder
	Rollback            *deployment.Rollback
	GitHubWebhookSecret string
	GitHubClientID      string
	GitHubClientSecret  string
	DashboardURL        string
	Mailer              *mailer.Mailer
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func NewRouter(deps *Dependencies) http.Handler {
	mux := http.NewServeMux()

	githubOAuth := auth.NewGitHubOAuth(deps.GitHubClientID, deps.GitHubClientSecret)
	authHandler := handlers.NewAuthHandler(deps.DB, deps.Tokens, githubOAuth, deps.Redis, deps.DashboardURL, deps.Mailer)
	serverHandler := handlers.NewServerHandler(deps.ServerSvc)
	deploymentHandler := handlers.NewDeploymentHandler(deps.DeploymentSvc, deps.ServerSvc, deps.Builder, deps.Rollback)
	domainHandler := handlers.NewDomainHandler(deps.DomainSvc, deps.DeploymentSvc, deps.ServerSvc, deps.SSLSvc)
	sslHandler := handlers.NewSSLHandler(deps.DomainSvc, deps.SSLSvc)
	monitoringHandler := handlers.NewMonitoringHandler(deps.ServerSvc, deps.Redis)
	backupHandler := handlers.NewBackupHandler(deps.BackupSvc)
	teamHandler := handlers.NewTeamHandler(deps.DB, deps.Mailer, deps.DashboardURL)
	securityHandler := handlers.NewSecurityHandler(deps.DB)
	fileHandler := handlers.NewFileHandler(deps.DeploymentSvc, deps.ServerSvc)
	databaseHandler := handlers.NewDatabaseHandler(deps.DB)
	terminalHandler := handlers.NewTerminalHandler(deps.ServerSvc)
	webhookHandler := handlers.NewWebhookHandler(deps.DeploymentSvc, deps.Builder, deps.GitHubWebhookSecret)

	requireAuth := auth.Middleware(deps.Tokens)
	loginLimiter := auth.NewRateLimiter(deps.Redis, 10, 5*time.Minute)
	registerLimiter := auth.NewRateLimiter(deps.Redis, 5, time.Hour)

	mux.Handle("POST /api/v1/auth/register/start", registerLimiter.Middleware("register")(http.HandlerFunc(authHandler.RegisterStart)))
	mux.HandleFunc("GET /api/v1/auth/register/confirm", authHandler.RegisterConfirm)
	mux.HandleFunc("GET /api/v1/auth/register/poll", authHandler.RegisterPoll)
	mux.Handle("POST /api/v1/auth/login/start", loginLimiter.Middleware("login")(http.HandlerFunc(authHandler.LoginStart)))
	mux.HandleFunc("GET /api/v1/auth/login/confirm", authHandler.LoginConfirm)
	mux.HandleFunc("GET /api/v1/auth/login/poll", authHandler.LoginPoll)
	mux.Handle("GET /api/v1/auth/me", requireAuth(http.HandlerFunc(authHandler.Me)))
	mux.HandleFunc("GET /api/v1/auth/github", authHandler.GitHubLogin)
	mux.HandleFunc("GET /api/v1/auth/github/callback", authHandler.GitHubCallback)

	mux.HandleFunc("POST /api/v1/servers/register", serverHandler.Register)
	mux.HandleFunc("POST /api/v1/servers/{id}/heartbeat", serverHandler.Heartbeat)
	mux.Handle("POST /api/v1/servers", requireAuth(http.HandlerFunc(serverHandler.Create)))
	mux.Handle("GET /api/v1/servers", requireAuth(http.HandlerFunc(serverHandler.List)))
	mux.Handle("DELETE /api/v1/servers/{id}", requireAuth(http.HandlerFunc(serverHandler.Delete)))
	mux.Handle("GET /api/v1/servers/{id}/metrics", requireAuth(http.HandlerFunc(monitoringHandler.GetMetrics)))
	mux.Handle("POST /api/v1/servers/{id}/exec", requireAuth(http.HandlerFunc(terminalHandler.Execute)))

	mux.Handle("POST /api/v1/deployments", requireAuth(http.HandlerFunc(deploymentHandler.Create)))
	mux.Handle("GET /api/v1/deployments", requireAuth(http.HandlerFunc(deploymentHandler.List)))
	mux.Handle("GET /api/v1/deployments/{id}", requireAuth(http.HandlerFunc(deploymentHandler.Get)))
	mux.Handle("GET /api/v1/deployments/{id}/logs", requireAuth(http.HandlerFunc(deploymentHandler.Logs)))
	mux.Handle("POST /api/v1/deployments/{id}/rollback", requireAuth(http.HandlerFunc(deploymentHandler.Rollback)))
	mux.Handle("POST /api/v1/deployments/{id}/backups", requireAuth(http.HandlerFunc(backupHandler.Create)))
	mux.Handle("GET /api/v1/deployments/{id}/backups", requireAuth(http.HandlerFunc(backupHandler.List)))
	mux.Handle("GET /api/v1/deployments/{id}/files", requireAuth(http.HandlerFunc(fileHandler.List)))
	mux.Handle("POST /api/v1/deployments/{id}/files", requireAuth(http.HandlerFunc(fileHandler.Upload)))
	mux.Handle("GET /api/v1/deployments/{id}/files/download", requireAuth(http.HandlerFunc(fileHandler.Download)))

	mux.Handle("POST /api/v1/deployments/static", requireAuth(http.HandlerFunc(deploymentHandler.CreateStatic)))

	mux.Handle("POST /api/v1/domains", requireAuth(http.HandlerFunc(domainHandler.Create)))
	mux.Handle("GET /api/v1/domains", requireAuth(http.HandlerFunc(domainHandler.List)))
	mux.Handle("POST /api/v1/domains/{id}/verify", requireAuth(http.HandlerFunc(domainHandler.Verify)))
	mux.Handle("DELETE /api/v1/domains/{id}", requireAuth(http.HandlerFunc(domainHandler.Delete)))
	mux.Handle("GET /api/v1/domains/{id}/ssl-status", requireAuth(http.HandlerFunc(sslHandler.Status)))

	mux.Handle("POST /api/v1/databases", requireAuth(http.HandlerFunc(databaseHandler.Create)))
	mux.Handle("GET /api/v1/databases", requireAuth(http.HandlerFunc(databaseHandler.List)))

	mux.Handle("POST /api/v1/teams/{id}/members", requireAuth(http.HandlerFunc(teamHandler.InviteMember)))
	mux.Handle("GET /api/v1/teams/{id}/members", requireAuth(http.HandlerFunc(teamHandler.ListMembers)))
	mux.Handle("DELETE /api/v1/teams/{id}/members/{user_id}", requireAuth(http.HandlerFunc(teamHandler.RemoveMember)))
	mux.Handle("GET /api/v1/teams/mine", requireAuth(http.HandlerFunc(teamHandler.ListMine)))
	mux.HandleFunc("GET /api/v1/teams/invites/info", teamHandler.InviteInfo)
	mux.Handle("POST /api/v1/teams/invites/accept", requireAuth(http.HandlerFunc(teamHandler.AcceptInvite)))

	mux.Handle("GET /api/v1/security/audit-logs", requireAuth(http.HandlerFunc(securityHandler.AuditLogs)))

	mux.HandleFunc("POST /api/v1/webhooks/github", webhookHandler.GitHub)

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

	return securityHeaders(mux)
}
