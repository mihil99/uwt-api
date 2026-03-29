// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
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

// SetPatch represents partial update fields for a set.
// Used for PATCH operations where only non-nil fields are updated.
type SetPatch struct {
	Type           *SetType         `db:"set_type"`
	SetInformation *json.RawMessage `db:"set_information"`
}

// SetCreate is the request DTO for creating a set.
type SetCreate struct {
	Type           SetType         `json:"setType"`
	SetInformation json.RawMessage `json:"setInformation"`
}

// SetUpdate is the request DTO for partially updating a set.
type SetUpdate struct {
	Type           *SetType         `json:"setType,omitempty"`
	SetInformation *json.RawMessage `json:"setInformation,omitempty"`
}

// SetResponse is the response DTO for set retrieval operations.
type SetResponse struct {
	Id             Id              `json:"id"`
	Type           SetType         `json:"setType"`
	SetInformation json.RawMessage `json:"setInformation"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

// SetUpdateResponse is the response DTO returned after updating a set.
type SetUpdateResponse struct {
	Id             Id              `json:"id"`
	Type           SetType         `json:"setType"`
	SetInformation json.RawMessage `json:"setInformation"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

// SetCreateResponse is the response DTO returned after creating a set.
type SetCreateResponse struct {
	Id             uint64          `json:"id"`
	Type           SetType         `json:"setType"`
	SetInformation json.RawMessage `json:"setInformation"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

// SetRepository defines data access operations for set entities.
type SetRepository interface {
	Create(ctx context.Context, set *Set) error
	GetById(ctx context.Context, id uint64) (*Set, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]*Set, error)
	Update(ctx context.Context, id uint64, patch *SetPatch) (*Set, error)
	Delete(ctx context.Context, id uint64) error
	WithTx(tx pgx.Tx) SetRepository
}

// SetService defines business logic operations for set entities.
type SetService interface {
	Create(ctx context.Context, set *SetCreate) (*SetCreateResponse, error)
	GetById(ctx context.Context, id uint64) (*SetResponse, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]SetResponse, error)
	Update(ctx context.Context, id uint64, set *SetUpdate) (*SetUpdateResponse, error)
	Delete(ctx context.Context, id uint64) error
}
