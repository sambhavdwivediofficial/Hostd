package models

import "time"

type Database struct {
	ID        string    `json:"id"`
	TeamID    string    `json:"team_id"`
	ServerID  string    `json:"server_id"`
	Name      string    `json:"name"`
	Engine    string    `json:"engine"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
