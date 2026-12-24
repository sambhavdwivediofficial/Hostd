package models

import "time"

type Domain struct {
	ID           string    `json:"id"`
	DeploymentID string    `json:"deployment_id"`
	Hostname     string    `json:"hostname"`
	Verified     bool      `json:"verified"`
	SSLStatus    string    `json:"ssl_status"`
	CreatedAt    time.Time `json:"created_at"`
}
