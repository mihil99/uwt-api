// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// WorkoutItem represents an individual exercise within a workout template.
// Supports up to 3 exercises for supersets or compound movements.
type WorkoutItem struct {
	Id          uint64     `db:"id"`
	WorkoutId   uint64     `db:"workout_id"`
	Exercise1Id uint64     `db:"exercise1_id"`
	Exercise2Id *uint64    `db:"exercise2_id"`
	Exercise3Id *uint64    `db:"exercise3_id"`
	OrderIndex  uint8      `db:"order_index"`
	SetsId      uint64     `db:"sets_id"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
}

// WorkoutItemPatch represents partial update fields for a workout item.
// Used for PATCH operations where only non-nil fields are updated.
type WorkoutItemPatch struct {
	Exercise1Id *uint64 `db:"exercise1_id"`
	Exercise2Id *uint64 `db:"exercise2_id"`
	Exercise3Id *uint64 `db:"exercise3_id"`
	OrderIndex  *uint8  `db:"order_index"`
	SetsId      *uint64 `db:"sets_id"`
}

// WorkoutItemCreate is the request DTO for creating a workout item.
type WorkoutItemCreate struct {
	WorkoutId   uint64  `json:"workoutId"`
	Exercise1Id uint64  `json:"exercise1Id"`
	Exercise2Id *uint64 `json:"exercise2Id,omitempty"`
	Exercise3Id *uint64 `json:"exercise3Id,omitempty"`
	OrderIndex  uint8   `json:"orderIndex"`
	SetsId      uint64  `json:"setsId"`
}

// WorkoutItemCreateResponse is the response DTO returned after creating a workout item.
type WorkoutItemCreateResponse struct {
	Id          Id        `json:"id"`
	WorkoutId   Id        `json:"workoutId"`
	Exercise1Id Id        `json:"exercise1Id"`
	Exercise2Id *Id       `json:"exercise2Id,omitempty"`
	Exercise3Id *Id       `json:"exercise3Id,omitempty"`
	OrderIndex  uint8     `json:"orderIndex"`
	SetsId      Id        `json:"setsId"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// WorkoutItemResponse is the response DTO for workout item retrieval operations.
type WorkoutItemResponse struct {
	Id          Id        `json:"id"`
	WorkoutId   Id        `json:"workoutId"`
	Exercise1Id Id        `json:"exercise1Id"`
	Exercise2Id *Id       `json:"exercise2Id,omitempty"`
	Exercise3Id *Id       `json:"exercise3Id,omitempty"`
	OrderIndex  uint8     `json:"orderIndex"`
	SetsId      Id        `json:"setsId"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// WorkoutItemUpdate is the request DTO for partially updating a workout item.
type WorkoutItemUpdate struct {
	Exercise1Id *uint64 `json:"exercise1Id,omitempty"`
	Exercise2Id *uint64 `json:"exercise2Id,omitempty"`
	Exercise3Id *uint64 `json:"exercise3Id,omitempty"`
	OrderIndex  *uint8  `json:"orderIndex,omitempty"`
	SetsId      *uint64 `json:"setsId,omitempty"`
}

// WorkoutItemUpdateResponse is the response DTO returned after updating a workout item.
type WorkoutItemUpdateResponse struct {
	Id          Id        `json:"id"`
	WorkoutId   Id        `json:"workoutId"`
	Exercise1Id Id        `json:"exercise1Id"`
	Exercise2Id *Id       `json:"exercise2Id,omitempty"`
	Exercise3Id *Id       `json:"exercise3Id,omitempty"`
	OrderIndex  uint8     `json:"orderIndex"`
	SetsId      Id        `json:"setsId"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// WorkoutItemRepository defines data access operations for workout item entities.
type WorkoutItemRepository interface {
	Create(ctx context.Context, workoutItem *WorkoutItem) error
	GetById(ctx context.Context, id uint64) (*WorkoutItem, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]*WorkoutItem, error)
	Update(ctx context.Context, id uint64, patch *WorkoutItemPatch) (*WorkoutItem, error)
	Delete(ctx context.Context, id uint64) error
	WithTx(tx pgx.Tx) WorkoutItemRepository
}

// WorkoutItemService defines business logic operations for workout item entities.
type WorkoutItemService interface {
	Create(ctx context.Context, workoutItem *WorkoutItemCreate) (*WorkoutItemCreateResponse, error)
	GetById(ctx context.Context, id uint64) (*WorkoutItemResponse, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]WorkoutItemResponse, error)
	Update(ctx context.Context, id uint64, workoutItem *WorkoutItemUpdate) (*WorkoutItemUpdateResponse, error)
	Delete(ctx context.Context, id uint64) error
}
