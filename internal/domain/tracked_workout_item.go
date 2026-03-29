// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

// TrackedWorkoutItem represents an individual exercise being tracked within a workout session.
// TrackingInformation is stored as JSON for flexible tracking data (reps, weight, etc.).
type TrackedWorkoutItem struct {
	Id                  uint64          `db:"id"`
	TrackedWorkoutId    uint64          `db:"tracked_workout_id"`
	WorkoutItemId       uint64          `db:"workout_item_id"`
	Status              TrackingStatus  `db:"status"`
	TrackingInformation json.RawMessage `db:"tracking_information"`
	CreatedAt           time.Time       `db:"created_at"`
	UpdatedAt           time.Time       `db:"updated_at"`
	DeletedAt           *time.Time      `db:"deleted_at"`
}

// TrackedWorkoutItemPatch represents partial update fields for a tracked workout item.
// Used for PATCH operations where only non-nil fields are updated.
type TrackedWorkoutItemPatch struct {
	Status              *TrackingStatus  `db:"status"`
	TrackingInformation *json.RawMessage `db:"tracking_information"`
}

// TrackedWorkoutItemCreate is the request DTO for creating a tracked workout item.
type TrackedWorkoutItemCreate struct {
	TrackedWorkoutId    uint64          `json:"trackedWorkoutId"`
	WorkoutItemId       uint64          `json:"workoutItemId"`
	Status              TrackingStatus  `json:"status"`
	TrackingInformation json.RawMessage `json:"trackingInformation"`
}

// TrackedWorkoutItemCreateResponse is the response DTO returned after creating a tracked workout item.
type TrackedWorkoutItemCreateResponse struct {
	Id                  Id              `json:"id"`
	TrackedWorkoutId    Id              `json:"trackedWorkoutId"`
	WorkoutItemId       Id              `json:"workoutItemId"`
	Status              TrackingStatus  `json:"status"`
	TrackingInformation json.RawMessage `json:"trackingInformation"`
	CreatedAt           time.Time       `json:"createdAt"`
	UpdatedAt           time.Time       `json:"updatedAt"`
}

// TrackedWorkoutItemResponse is the response DTO for tracked workout item retrieval operations.
type TrackedWorkoutItemResponse struct {
	Id                  Id              `json:"id"`
	TrackedWorkoutId    Id              `json:"trackedWorkoutId"`
	WorkoutItemId       Id              `json:"workoutItemId"`
	Status              TrackingStatus  `json:"status"`
	TrackingInformation json.RawMessage `json:"trackingInformation"`
	CreatedAt           time.Time       `json:"createdAt"`
	UpdatedAt           time.Time       `json:"updatedAt"`
}

// TrackedWorkoutItemUpdate is the request DTO for partially updating a tracked workout item.
type TrackedWorkoutItemUpdate struct {
	Status              *TrackingStatus  `json:"status,omitempty"`
	TrackingInformation *json.RawMessage `json:"trackingInformation,omitempty"`
}

// TrackedWorkoutItemUpdateResponse is the response DTO returned after updating a tracked workout item.
type TrackedWorkoutItemUpdateResponse struct {
	Id                  Id              `json:"id"`
	TrackedWorkoutId    Id              `json:"trackedWorkoutId"`
	WorkoutItemId       Id              `json:"workoutItemId"`
	Status              TrackingStatus  `json:"status"`
	TrackingInformation json.RawMessage `json:"trackingInformation"`
	CreatedAt           time.Time       `json:"createdAt"`
	UpdatedAt           time.Time       `json:"updatedAt"`
}

// TrackedWorkoutItemRepository defines data access operations for tracked workout item entities.
type TrackedWorkoutItemRepository interface {
	Create(ctx context.Context, trackedWorkoutItem *TrackedWorkoutItem) error
	GetById(ctx context.Context, id uint64) (*TrackedWorkoutItem, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]*TrackedWorkoutItem, error)
	Update(ctx context.Context, id uint64, patch *TrackedWorkoutItemPatch) (*TrackedWorkoutItem, error)
	Delete(ctx context.Context, id uint64) error
	WithTx(tx pgx.Tx) TrackedWorkoutItemRepository
}

// TrackedWorkoutItemService defines business logic operations for tracked workout item entities.
type TrackedWorkoutItemService interface {
	Create(ctx context.Context, trackedWorkoutItem *TrackedWorkoutItemCreate) (*TrackedWorkoutItemCreateResponse, error)
	GetById(ctx context.Context, id uint64) (*TrackedWorkoutItemResponse, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]TrackedWorkoutItemResponse, error)
	Update(ctx context.Context, id uint64, trackedWorkoutItem *TrackedWorkoutItemUpdate) (*TrackedWorkoutItemUpdateResponse, error)
	Delete(ctx context.Context, id uint64) error
}
