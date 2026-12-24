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

func (s *DeploymentService) Create(ctx context.Context, teamID, serverID, repoURL, gitRef, buildCommand string, env map[string]string) (*models.Deployment, error) {
	id := uuid.NewString()
	envJSON, err := json.Marshal(env)
	if err != nil {
		return nil, err
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO deployments (id, server_id, team_id, repo_url, git_ref, build_command, environment, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending')
	`, id, serverID, teamID, repoURL, gitRef, buildCommand, envJSON)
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
	var d models.Deployment
	var envJSON []byte

	err := s.db.QueryRow(ctx, `
		SELECT id, server_id, team_id, repo_url, git_ref, build_command, environment, status, stage, message, created_at, updated_at
		FROM deployments WHERE id = $1
	`, id).Scan(&d.ID, &d.ServerID, &d.TeamID, &d.RepoURL, &d.GitRef, &d.BuildCommand, &envJSON, &d.Status, &d.Stage, &d.Message, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("deployment not found")
		}
		return nil, err
	}

	json.Unmarshal(envJSON, &d.Environment)
	return &d, nil
}

func (s *DeploymentService) ListByTeam(ctx context.Context, teamID string) ([]models.Deployment, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, server_id, team_id, repo_url, git_ref, build_command, environment, status, stage, message, created_at, updated_at
		FROM deployments WHERE team_id = $1 ORDER BY created_at DESC
	`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deployments []models.Deployment
	for rows.Next() {
		var d models.Deployment
		var envJSON []byte
		if err := rows.Scan(&d.ID, &d.ServerID, &d.TeamID, &d.RepoURL, &d.GitRef, &d.BuildCommand, &envJSON, &d.Status, &d.Stage, &d.Message, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal(envJSON, &d.Environment)
		deployments = append(deployments, d)
	}

	return deployments, rows.Err()
}

func (s *DeploymentService) LastSuccessfulBefore(ctx context.Context, serverID, beforeID string) (*models.Deployment, error) {
	var d models.Deployment
	var envJSON []byte

	err := s.db.QueryRow(ctx, `
		SELECT id, server_id, team_id, repo_url, git_ref, build_command, environment, status, stage, message, created_at, updated_at
		FROM deployments
		WHERE server_id = $1 AND status = 'running' AND id != $2
		ORDER BY created_at DESC
		LIMIT 1
	`, serverID, beforeID).Scan(&d.ID, &d.ServerID, &d.TeamID, &d.RepoURL, &d.GitRef, &d.BuildCommand, &envJSON, &d.Status, &d.Stage, &d.Message, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("no previous successful deployment found")
		}
		return nil, err
	}

	json.Unmarshal(envJSON, &d.Environment)
	return &d, nil
}
