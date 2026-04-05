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

// WorkoutItemUri is the URI parameter binding for workout item endpoints.
type WorkoutItemUri struct {
	Id Id `uri:"workoutItemId" binding:"required"`
}

// WorkoutItemByWorkoutUri is the URI parameter binding for nested workout item routes.
type WorkoutItemByWorkoutUri struct {
	WorkoutId Id `uri:"workoutId" binding:"required"`
}

// WorkoutItemCreate is the request DTO for creating a workout item.
type WorkoutItemCreate struct {
	Exercise1Id Id    `json:"exercise1Id" binding:"required"`
	Exercise2Id *Id   `json:"exercise2Id,omitempty"`
	Exercise3Id *Id   `json:"exercise3Id,omitempty"`
	OrderIndex  uint8 `json:"orderIndex" binding:"required,min=1"`
	SetsId      Id    `json:"setsId" binding:"required"`
}

// WorkoutItemResponse is the response DTO for workout item retrieval operations.
type WorkoutItemResponse struct {
	Id          Id           `json:"id"`
	WorkoutId   Id           `json:"workoutId"`
	Exercise1Id Id           `json:"exercise1Id"`
	Exercise2Id *Id          `json:"exercise2Id,omitempty"`
	Exercise3Id *Id          `json:"exercise3Id,omitempty"`
	OrderIndex  uint8        `json:"orderIndex"`
	SetsId      Id           `json:"setsId"`
	Set         *SetResponse `json:"set,omitempty"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
}

// WorkoutItemUpdate is the request DTO for partially updating a workout item.
type WorkoutItemUpdate struct {
	Exercise1Id *Id    `json:"exercise1Id,omitempty"`
	Exercise2Id *Id    `json:"exercise2Id,omitempty"`
	Exercise3Id *Id    `json:"exercise3Id,omitempty"`
	OrderIndex  *uint8 `json:"orderIndex,omitempty"`
	SetsId      *Id    `json:"setsId,omitempty"`
}

// WorkoutItemRepository defines data access operations for workout item entities.
type WorkoutItemRepository interface {
	Create(ctx context.Context, ownerId uint64, workoutItem *WorkoutItem) error
	GetById(ctx context.Context, ownerId uint64, id uint64) (*WorkoutItem, error)
	ListByWorkoutId(ctx context.Context, ownerId uint64, workoutId uint64, limit *uint, offset *uint) ([]*WorkoutItem, error)
	Update(ctx context.Context, ownerId uint64, id uint64, patch *WorkoutItemPatch) (*WorkoutItem, error)
	Delete(ctx context.Context, ownerId uint64, id uint64) error
	WithTx(tx pgx.Tx) WorkoutItemRepository
}

// WorkoutItemService defines business logic operations for workout item entities.
type WorkoutItemService interface {
	Create(ctx context.Context, workoutId uint64, workoutItem *WorkoutItemCreate) (*WorkoutItemResponse, error)
	GetById(ctx context.Context, id uint64) (*WorkoutItemResponse, error)
	ListByWorkoutId(ctx context.Context, workoutId uint64, limit *uint, offset *uint) ([]WorkoutItemResponse, error)
	Update(ctx context.Context, id uint64, workoutItem *WorkoutItemUpdate) (*WorkoutItemResponse, error)
	Delete(ctx context.Context, id uint64) error
}
