// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"encoding/json"
	"time"
)

// Set represents a collection of exercise sets with associated metadata.
// SetInformation is stored as JSON for flexible set-specific data.
type Set struct {
	Id             uint64          `db:"id"`
	Type           SetType         `db:"set_type"`
	SetInformation json.RawMessage `db:"set_information"`
	Hash           string          `db:"hash"`
	CreatedAt      time.Time       `db:"created_at"`
	UpdatedAt      time.Time       `db:"updated_at"`
	DeletedAt      *time.Time      `db:"deleted_at"`
}
