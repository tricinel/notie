package models

import "time"

// Notebook represents a notebook entry in the database
type Notebook struct {
	ID        int       `json:"id"`
	Alias     string    `json:"alias"`
	Path      string    `json:"path"`
	IsCurrent bool      `json:"is_current"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
