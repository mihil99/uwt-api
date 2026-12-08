// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// TrackedWorkout represents an active workout session for a user.
// Tracks the current status and links to the source workout template.
type TrackedWorkout struct {
	Id        uint64         `db:"id"`
	WorkoutId *uint64        `db:"workout_id"`
	UserId    uint64         `db:"user_id"`
	Status    TrackingStatus `db:"status"`
	AsPlanned bool           `db:"as_planned"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt time.Time      `db:"updated_at"`
	DeletedAt *time.Time     `db:"deleted_at"`
}

// TrackedWorkoutPatch represents partial update fields for a tracked workout.
// Used for PATCH operations where only non-nil fields are updated.
type TrackedWorkoutPatch struct {
	Status    *TrackingStatus `db:"status"`
	AsPlanned *bool           `db:"as_planned"`
}

// TrackedWorkoutUri is the URI parameter binding for tracked workout endpoints.
type TrackedWorkoutUri struct {
	Id Id `uri:"trackedWorkoutId" binding:"required"`
}

// TrackedWorkoutCreate is the request DTO for starting a tracked workout.
type TrackedWorkoutCreate struct {
	WorkoutId *Id `json:"workoutId,omitempty"`
}

// TrackedWorkoutCreateResponse is the response DTO returned after creating a tracked workout.
type TrackedWorkoutCreateResponse struct {
	Id        Id             `json:"id"`
	WorkoutId *Id            `json:"workoutId,omitempty"`
	UserId    Id             `json:"userId"`
	Status    TrackingStatus `json:"status"`
	AsPlanned bool           `json:"asPlanned"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

// TrackedWorkoutResponse is the response DTO for tracked workout retrieval operations.
type TrackedWorkoutResponse struct {
	Id        Id             `json:"id"`
	WorkoutId *Id            `json:"workoutId,omitempty"`
	UserId    Id             `json:"userId"`
	Status    TrackingStatus `json:"status"`
	AsPlanned bool           `json:"asPlanned"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

// TrackedWorkoutUpdate is the request DTO for updating tracked workout status.
type TrackedWorkoutUpdate struct {
	Status    *TrackingStatus `json:"status,omitempty"`
	AsPlanned *bool           `json:"asPlanned,omitempty"`
}

// TrackedWorkoutUpdateResponse is the response DTO returned after updating a tracked workout.
type TrackedWorkoutUpdateResponse struct {
	Id        Id             `json:"id"`
	WorkoutId *Id            `json:"workoutId,omitempty"`
	UserId    Id             `json:"userId"`
	Status    TrackingStatus `json:"status"`
	AsPlanned bool           `json:"asPlanned"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

// TrackedWorkoutRepository defines data access operations for tracked workout entities.
type TrackedWorkoutRepository interface {
	Create(ctx context.Context, trackedWorkout *TrackedWorkout) error
	GetById(ctx context.Context, id uint64) (*TrackedWorkout, error)
	List(ctx context.Context, userId uint64, status *TrackingStatus, limit *uint, offset *uint) ([]*TrackedWorkout, error)
	Update(ctx context.Context, id uint64, ownerId uint64, patch *TrackedWorkoutPatch) (*TrackedWorkout, error)
	Delete(ctx context.Context, id uint64, ownerId uint64) error
	WithTx(tx pgx.Tx) TrackedWorkoutRepository
}

// TrackedWorkoutService defines business logic operations for tracked workout entities.
type TrackedWorkoutService interface {
	Create(ctx context.Context, trackedWorkout *TrackedWorkoutCreate) (*TrackedWorkoutCreateResponse, error)
	GetById(ctx context.Context, id uint64) (*TrackedWorkoutResponse, error)
	List(ctx context.Context, status *TrackingStatus, limit *uint, offset *uint) ([]TrackedWorkoutResponse, error)
	Update(ctx context.Context, id uint64, trackedWorkout *TrackedWorkoutUpdate) (*TrackedWorkoutUpdateResponse, error)
	Delete(ctx context.Context, id uint64) error
}
