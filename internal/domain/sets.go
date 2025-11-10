// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"encoding/json"
	"time"
)

// Set represents a collection of exercise sets with associated metadata.
// SetInformation is stored as JSON for flexible set-specific data.
type Set struct {
	Id             uint64
	Type           SetType
	SetInformation json.RawMessage
	Hash           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}
