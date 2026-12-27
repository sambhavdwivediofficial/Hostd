package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
)

type ServerService struct {
	db *pgxpool.Pool
}

func NewServerService(db *pgxpool.Pool) *ServerService {
	return &ServerService{db: db}
}

func generateSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *ServerService) Create(ctx context.Context, teamID, name string) (*models.Server, error) {
	secret, err := generateSecret()
	if err != nil {
		return nil, fmt.Errorf("failed to generate shared secret: %w", err)
	}

	id := uuid.NewString()

	_, err = s.db.Exec(ctx, `
		INSERT INTO servers (id, team_id, name, shared_secret, status)
		VALUES ($1, $2, $3, $4, 'provisioning')
	`, id, teamID, name, secret)
	if err != nil {
		return nil, fmt.Errorf("failed to create server: %w", err)
	}

	return s.GetByID(ctx, id)
}

func (s *ServerService) Confirm(ctx context.Context, serverID, sharedSecret, ipAddress string, grpcPort int) error {
	var exists bool
	if err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM servers WHERE id = $1)`, serverID).Scan(&exists); err != nil {
		return fmt.Errorf("failed to check server: %w", err)
	}
	if !exists {
		return fmt.Errorf("server id %s does not exist in the database — it was probably deleted/reset; create a new server in the dashboard and copy its fresh id/secret into agent.yaml", serverID)
	}

	tag, err := s.db.Exec(ctx, `
		UPDATE servers
		SET ip_address = $1, grpc_port = $2, status = 'online', last_heartbeat_at = now()
		WHERE id = $3 AND shared_secret = $4
	`, ipAddress, grpcPort, serverID, sharedSecret)
	if err != nil {
		return fmt.Errorf("failed to confirm server: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("shared secret does not match server id %s — re-copy the exact secret shown when that server was created", serverID)
	}
	return nil
}

func (s *ServerService) Heartbeat(ctx context.Context, serverID, sharedSecret string) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE servers SET status = 'online', last_heartbeat_at = now()
		WHERE id = $1 AND shared_secret = $2
	`, serverID, sharedSecret)
	if err != nil {
		return fmt.Errorf("failed to record heartbeat: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("server not found or shared secret mismatch")
	}
	return nil
}

func (s *ServerService) GetByID(ctx context.Context, id string) (*models.Server, error) {
	var srv models.Server
	var lastHeartbeat *time.Time

	err := s.db.QueryRow(ctx, `
		SELECT id, team_id, name, hostname, ip_address, grpc_port, shared_secret, status, last_heartbeat_at, created_at
		FROM servers WHERE id = $1
	`, id).Scan(&srv.ID, &srv.TeamID, &srv.Name, &srv.Hostname, &srv.IPAddress, &srv.GRPCPort, &srv.SharedSecret, &srv.Status, &lastHeartbeat, &srv.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("server not found")
		}
		return nil, err
	}

	srv.LastHeartbeatAt = lastHeartbeat
	return &srv, nil
}

func (s *ServerService) ListByTeam(ctx context.Context, teamID string) ([]models.Server, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, team_id, name, hostname, ip_address, grpc_port, shared_secret, status, last_heartbeat_at, created_at
		FROM servers WHERE team_id = $1 ORDER BY created_at DESC
	`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var servers []models.Server
	for rows.Next() {
		var srv models.Server
		var lastHeartbeat *time.Time
		if err := rows.Scan(&srv.ID, &srv.TeamID, &srv.Name, &srv.Hostname, &srv.IPAddress, &srv.GRPCPort, &srv.SharedSecret, &srv.Status, &lastHeartbeat, &srv.CreatedAt); err != nil {
			return nil, err
		}
		srv.LastHeartbeatAt = lastHeartbeat
		servers = append(servers, srv)
	}

	return servers, rows.Err()
}

func (s *ServerService) Delete(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM servers WHERE id = $1`, id)
	return err
}

func (s *ServerService) MarkStaleOffline(ctx context.Context, staleAfterSeconds int) error {
	_, err := s.db.Exec(ctx, `
		UPDATE servers
		SET status = 'offline'
		WHERE status = 'online'
		  AND (last_heartbeat_at IS NULL OR last_heartbeat_at < now() - make_interval(secs => $1))
	`, staleAfterSeconds)
	return err
}

func FormatAddress(ip string, port int) string {
	host := ip
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	return fmt.Sprintf("%s:%d", host, port)
}

func (s *ServerService) Address(ctx context.Context, serverID string) (string, error) {
	srv, err := s.GetByID(ctx, serverID)
	if err != nil {
		return "", err
	}
	return FormatAddress(srv.IPAddress, srv.GRPCPort), nil
}

func (s *ServerService) IsTeamMember(ctx context.Context, teamID, userID string) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM team_members WHERE team_id = $1 AND user_id = $2)
	`, teamID, userID).Scan(&exists)
	return exists, err
}
