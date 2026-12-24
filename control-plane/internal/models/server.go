package models

import "time"

type Server struct {
	ID              string     `json:"id"`
	TeamID          string     `json:"team_id"`
	Name            string     `json:"name"`
	Hostname        string     `json:"hostname"`
	IPAddress       string     `json:"ip_address"`
	GRPCPort        int        `json:"grpc_port"`
	SharedSecret    string     `json:"-"`
	Status          string     `json:"status"`
	LastHeartbeatAt *time.Time `json:"last_heartbeat_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}
