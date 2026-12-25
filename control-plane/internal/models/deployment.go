package models

import "time"

type Deployment struct {
	ID            string            `json:"id"`
	ServerID      string            `json:"server_id"`
	TeamID        string            `json:"team_id"`
	Kind          string            `json:"kind"`
	RepoURL       string            `json:"repo_url"`
	GitRef        string            `json:"git_ref"`
	BuildCommand  string            `json:"build_command"`
	Environment   map[string]string `json:"environment"`
	HostPort      int               `json:"host_port"`
	ContainerPort int               `json:"container_port"`
	Status        string            `json:"status"`
	Stage         string            `json:"stage"`
	Message       string            `json:"message"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}
