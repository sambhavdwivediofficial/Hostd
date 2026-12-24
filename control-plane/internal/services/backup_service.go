package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Backup struct {
	ID           string    `json:"id"`
	DeploymentID string    `json:"deployment_id"`
	S3Key        string    `json:"s3_key"`
	SizeBytes    int64     `json:"size_bytes"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type BackupService struct {
	db          *pgxpool.Pool
	s3Endpoint  string
	s3Region    string
	s3AccessKey string
	s3SecretKey string
	s3Bucket    string
}

func NewBackupService(db *pgxpool.Pool, s3Endpoint, s3Region, s3AccessKey, s3SecretKey, s3Bucket string) *BackupService {
	return &BackupService{
		db:          db,
		s3Endpoint:  s3Endpoint,
		s3Region:    s3Region,
		s3AccessKey: s3AccessKey,
		s3SecretKey: s3SecretKey,
		s3Bucket:    s3Bucket,
	}
}

func (s *BackupService) Create(ctx context.Context, deploymentID string, data []byte) (*Backup, error) {
	id := uuid.NewString()
	s3Key := fmt.Sprintf("backups/%s/%s.tar.gz", deploymentID, id)

	if err := s.uploadToS3(ctx, s3Key, data); err != nil {
		return nil, fmt.Errorf("failed to upload backup: %w", err)
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO backups (id, deployment_id, s3_key, size_bytes, status) VALUES ($1, $2, $3, $4, 'completed')
	`, id, deploymentID, s3Key, len(data))
	if err != nil {
		return nil, fmt.Errorf("failed to record backup: %w", err)
	}

	return s.GetByID(ctx, id)
}

func (s *BackupService) GetByID(ctx context.Context, id string) (*Backup, error) {
	var b Backup
	err := s.db.QueryRow(ctx, `
		SELECT id, deployment_id, s3_key, size_bytes, status, created_at FROM backups WHERE id = $1
	`, id).Scan(&b.ID, &b.DeploymentID, &b.S3Key, &b.SizeBytes, &b.Status, &b.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("backup not found")
		}
		return nil, err
	}
	return &b, nil
}

func (s *BackupService) ListByDeployment(ctx context.Context, deploymentID string) ([]Backup, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, deployment_id, s3_key, size_bytes, status, created_at FROM backups WHERE deployment_id = $1 ORDER BY created_at DESC
	`, deploymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var backups []Backup
	for rows.Next() {
		var b Backup
		if err := rows.Scan(&b.ID, &b.DeploymentID, &b.S3Key, &b.SizeBytes, &b.Status, &b.CreatedAt); err != nil {
			return nil, err
		}
		backups = append(backups, b)
	}
	return backups, rows.Err()
}

func (s *BackupService) uploadToS3(ctx context.Context, key string, data []byte) error {
	host := strings.TrimPrefix(strings.TrimPrefix(s.s3Endpoint, "https://"), "http://")
	url := fmt.Sprintf("%s/%s/%s", s.s3Endpoint, s.s3Bucket, key)

	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")

	payloadHash := sha256Hex(data)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Host", host)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	req.Header.Set("Content-Type", "application/gzip")

	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", host, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"

	canonicalRequest := strings.Join([]string{
		"PUT",
		fmt.Sprintf("/%s/%s", s.s3Bucket, key),
		"",
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, s.s3Region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signingKey := s.deriveSigningKey(dateStamp)
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))

	authHeader := fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.s3AccessKey, credentialScope, signedHeaders, signature,
	)
	req.Header.Set("Authorization", authHeader)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("s3 upload rejected with status %d", resp.StatusCode)
	}

	return nil
}

func (s *BackupService) deriveSigningKey(dateStamp string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+s.s3SecretKey), dateStamp)
	kRegion := hmacSHA256(kDate, s.s3Region)
	kService := hmacSHA256(kRegion, "s3")
	return hmacSHA256(kService, "aws4_request")
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
