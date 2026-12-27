package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
)

type DeploymentService struct {
	db *pgxpool.Pool
}

func NewDeploymentService(db *pgxpool.Pool) *DeploymentService {
	return &DeploymentService{db: db}
}

const deploymentColumns = `id, server_id, team_id, kind, repo_url, git_ref, build_command, environment, host_port, container_port, status, stage, message, created_at, updated_at`

func scanDeployment(row interface{ Scan(dest ...interface{}) error }) (*models.Deployment, error) {
	var d models.Deployment
	var envJSON []byte
	err := row.Scan(&d.ID, &d.ServerID, &d.TeamID, &d.Kind, &d.RepoURL, &d.GitRef, &d.BuildCommand, &envJSON, &d.HostPort, &d.ContainerPort, &d.Status, &d.Stage, &d.Message, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(envJSON, &d.Environment)
	return &d, nil
}

func (s *DeploymentService) NextHostPort(ctx context.Context) (int, error) {
	var next int
	if err := s.db.QueryRow(ctx, `SELECT COALESCE(MAX(host_port), 20000) + 1 FROM deployments`).Scan(&next); err != nil {
		return 0, err
	}
	return next, nil
}

func (s *DeploymentService) Create(ctx context.Context, teamID, serverID, kind, repoURL, gitRef, buildCommand string, env map[string]string, hostPort, containerPort int) (*models.Deployment, error) {
	id := uuid.NewString()
	envJSON, err := json.Marshal(env)
	if err != nil {
		return nil, err
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO deployments (id, server_id, team_id, kind, repo_url, git_ref, build_command, environment, host_port, container_port, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'pending')
	`, id, serverID, teamID, kind, repoURL, gitRef, buildCommand, envJSON, hostPort, containerPort)
	if err != nil {
		return nil, fmt.Errorf("failed to create deployment: %w", err)
	}

	return s.GetByID(ctx, id)
}

func (s *DeploymentService) UpdateStatus(ctx context.Context, id, status, stage, message string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE deployments SET status = $1, stage = $2, message = $3, updated_at = now() WHERE id = $4
	`, status, stage, message, id)
	return err
}

func (s *DeploymentService) GetByID(ctx context.Context, id string) (*models.Deployment, error) {
	row := s.db.QueryRow(ctx, `SELECT `+deploymentColumns+` FROM deployments WHERE id = $1`, id)
	d, err := scanDeployment(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("deployment not found")
		}
		return nil, err
	}
	return d, nil
}

func (s *DeploymentService) ListByTeam(ctx context.Context, teamID string) ([]models.Deployment, error) {
	rows, err := s.db.Query(ctx, `SELECT `+deploymentColumns+` FROM deployments WHERE team_id = $1 ORDER BY created_at DESC`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deployments []models.Deployment
	for rows.Next() {
		d, err := scanDeployment(rows)
		if err != nil {
			return nil, err
		}
		deployments = append(deployments, *d)
	}
	return deployments, rows.Err()
}

func (s *DeploymentService) LastSuccessfulBefore(ctx context.Context, serverID, beforeID string) (*models.Deployment, error) {
	row := s.db.QueryRow(ctx, `
		SELECT `+deploymentColumns+`
		FROM deployments
		WHERE server_id = $1 AND status = 'running' AND id != $2
		ORDER BY created_at DESC
		LIMIT 1
	`, serverID, beforeID)
	d, err := scanDeployment(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("no previous successful deployment found")
		}
		return nil, err
	}
	return d, nil
}

func (s *DeploymentService) LatestByRepo(ctx context.Context, repoURL string) ([]models.Deployment, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT ON (server_id) `+deploymentColumns+`
		FROM deployments
		WHERE repo_url = $1 AND kind = 'git'
		ORDER BY server_id, created_at DESC
	`, repoURL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deployments []models.Deployment
	for rows.Next() {
		d, err := scanDeployment(rows)
		if err != nil {
			return nil, err
		}
		deployments = append(deployments, *d)
	}
	return deployments, rows.Err()
}
