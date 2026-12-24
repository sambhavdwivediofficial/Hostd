package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/models"
)

type DomainService struct {
	db *pgxpool.Pool
}

func NewDomainService(db *pgxpool.Pool) *DomainService {
	return &DomainService{db: db}
}

func (s *DomainService) Create(ctx context.Context, deploymentID, hostname string) (*models.Domain, error) {
	id := uuid.NewString()

	_, err := s.db.Exec(ctx, `
		INSERT INTO domains (id, deployment_id, hostname) VALUES ($1, $2, $3)
	`, id, deploymentID, hostname)
	if err != nil {
		return nil, fmt.Errorf("failed to create domain: %w", err)
	}

	return s.GetByID(ctx, id)
}

func (s *DomainService) MarkVerified(ctx context.Context, id string, verified bool) error {
	_, err := s.db.Exec(ctx, `UPDATE domains SET verified = $1 WHERE id = $2`, verified, id)
	return err
}

func (s *DomainService) UpdateSSLStatus(ctx context.Context, id, status string) error {
	_, err := s.db.Exec(ctx, `UPDATE domains SET ssl_status = $1 WHERE id = $2`, status, id)
	return err
}

func (s *DomainService) GetByID(ctx context.Context, id string) (*models.Domain, error) {
	var d models.Domain
	err := s.db.QueryRow(ctx, `
		SELECT id, deployment_id, hostname, verified, ssl_status, created_at FROM domains WHERE id = $1
	`, id).Scan(&d.ID, &d.DeploymentID, &d.Hostname, &d.Verified, &d.SSLStatus, &d.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("domain not found")
		}
		return nil, err
	}
	return &d, nil
}

func (s *DomainService) ListByDeployment(ctx context.Context, deploymentID string) ([]models.Domain, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, deployment_id, hostname, verified, ssl_status, created_at FROM domains WHERE deployment_id = $1 ORDER BY created_at DESC
	`, deploymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var domains []models.Domain
	for rows.Next() {
		var d models.Domain
		if err := rows.Scan(&d.ID, &d.DeploymentID, &d.Hostname, &d.Verified, &d.SSLStatus, &d.CreatedAt); err != nil {
			return nil, err
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}

func (s *DomainService) Delete(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM domains WHERE id = $1`, id)
	return err
}
