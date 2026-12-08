// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

// Workout represents a workout template created by a user.
// Workouts are user-owned and support soft deletion.
type Workout struct {
	Id        uint64     `db:"id"`
	UserId    uint64     `db:"user_id"`
	Title     string     `db:"title"`
	IsPublic  bool       `db:"is_public"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

// WorkoutPatch represents partial update fields for a workout.
// Used for PATCH operations where only non-nil fields are updated.
type WorkoutPatch struct {
	Title    *string `db:"title"`
	IsPublic *bool   `db:"is_public"`
}

// WorkoutResponse is the response DTO for workout retrieval operations.
type WorkoutResponse struct {
	Id        Id                    `json:"id"`
	UserId    Id                    `json:"userId"`
	Title     string                `json:"title"`
	IsPublic  bool                  `json:"is_public"`
	Items     []WorkoutItemResponse `json:"items,omitempty"`
	CreatedAt time.Time             `json:"created_at"`
	UpdatedAt time.Time             `json:"updated_at"`
	DeletedAt *time.Time            `json:"deleted_at"`
}

// WorkoutUri is the URI parameter binding for workout endpoints.
type WorkoutUri struct {
	Id Id `uri:"workoutId" binding:"required"`
}

// WorkoutCreate is the request DTO for workout creation.
type WorkoutCreate struct {
	Title    string                    `json:"title" binding:"required,min=1,max=255"`
	IsPublic bool                      `json:"is_public"`
	Items    []WorkoutItemCreateNested `json:"items,omitempty"`
}

// WorkoutItemSetConfigurationCreate defines set configuration for nested workout item creation.
type WorkoutItemSetConfigurationCreate struct {
	Type           SetType         `json:"setType" binding:"required"`
	SetInformation json.RawMessage `json:"setInformation" binding:"required"`
}

// WorkoutItemCreateNested is the nested workout item payload used in WorkoutCreate.
type WorkoutItemCreateNested struct {
	Exercise1Id Id                                `json:"exercise1Id" binding:"required"`
	Exercise2Id *Id                               `json:"exercise2Id,omitempty"`
	Exercise3Id *Id                               `json:"exercise3Id,omitempty"`
	OrderIndex  uint8                             `json:"orderIndex" binding:"required,min=1"`
	Set         WorkoutItemSetConfigurationCreate `json:"set" binding:"required"`
}

// WorkoutUpdate is the request DTO for workout updates.
// All fields are optional for partial updates.
type WorkoutUpdate struct {
	Title    *string                    `json:"title,omitempty" binding:"omitempty,min=1,max=255"`
	IsPublic *bool                      `json:"is_public,omitempty"`
	Items    *[]WorkoutItemCreateNested `json:"items,omitempty"`
}

// WorkoutReorderItems is the request DTO for reordering workout items.
type WorkoutReorderItems struct {
	ItemIds []Id `json:"itemIds" binding:"required,min=1"`
}

// WorkoutRepository defines the interface for workout data access operations.
type WorkoutRepository interface {
	Create(ctx context.Context, workout *Workout) error
	GetById(ctx context.Context, id uint64) (*Workout, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]*Workout, error)
	ListByOwner(ctx context.Context, ownerId uint64, isPublic *bool, limit *uint, offset *uint) ([]*Workout, error)
	ListPublic(ctx context.Context, limit *uint, offset *uint) ([]*Workout, error)
	Update(ctx context.Context, id uint64, ownerId uint64, patch *WorkoutPatch) (*Workout, error)
	Delete(ctx context.Context, id uint64, ownerId uint64) error
	WithTx(tx pgx.Tx) WorkoutRepository
}

// WorkoutService defines the interface for workout business logic operations.
type WorkoutService interface {
	Create(ctx context.Context, workout *WorkoutCreate) (*WorkoutResponse, error)
	GetById(ctx context.Context, id uint64) (*WorkoutResponse, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]WorkoutResponse, error)
	ListByVisibility(ctx context.Context, isPublic bool, limit *uint, offset *uint) ([]WorkoutResponse, error)
	ListPublic(ctx context.Context, limit *uint, offset *uint) ([]WorkoutResponse, error)
	Copy(ctx context.Context, id uint64) (*WorkoutResponse, error)
	ReorderItems(ctx context.Context, workoutId uint64, itemIds []Id) ([]WorkoutItemResponse, error)
	Update(ctx context.Context, id uint64, workout *WorkoutUpdate) (*WorkoutResponse, error)
	Delete(ctx context.Context, id uint64) error
}
