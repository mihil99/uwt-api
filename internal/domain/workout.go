// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// TODO: Needs rework for full workout creation with one api call.

// Workout represents a workout template created by a user.
// Contains a collection of WorkoutItems defining the exercises and their order.
type Workout struct {
	Id        uint64     `db:"id"`
	UserId    uint64     `db:"user_id"`
	Title     string     `db:"title"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

// WorkoutPatch represents partial update fields for a workout.
type WorkoutPatch struct {
	Title *string `db:"title"`
}

// WorkoutCreate is the request DTO for creating a workout.
type WorkoutCreate struct {
	UserId uint64 `json:"userId"`
	Title  string `json:"title"`
}

// WorkoutCreateResponse is the response DTO returned after creating a workout.
type WorkoutCreateResponse struct {
	Id        Id        `json:"id"`
	UserId    Id        `json:"userId"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// WorkoutResponse is the response DTO for workout retrieval operations.
type WorkoutResponse struct {
	Id        Id        `json:"id"`
	UserId    Id        `json:"userId"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// WorkoutUpdate is the request DTO for partially updating a workout.
type WorkoutUpdate struct {
	Title *string `json:"title"`
}

// WorkoutUpdateResponse is the response DTO returned after updating a workout.
type WorkoutUpdateResponse struct {
	Id        Id        `json:"id"`
	UserId    Id        `json:"userId"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// WorkoutRepository defines the interface for workout data access operations.
type WorkoutRepository interface {
	Create(ctx context.Context, workout *Workout) error
	GetById(ctx context.Context, id uint64) (*Workout, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]*Workout, error)
	Update(ctx context.Context, id uint64, patch *WorkoutPatch) (*Workout, error)
	Delete(ctx context.Context, id uint64) error
	WithTx(tx pgx.Tx) WorkoutRepository
}

// WorkoutService defines the interface for workout business logic operations.
type WorkoutService interface {
	Create(ctx context.Context, workout *WorkoutCreate) (*WorkoutCreateResponse, error)
	GetById(ctx context.Context, id uint64) (*WorkoutResponse, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]WorkoutResponse, error)
	Update(ctx context.Context, id uint64, workout *WorkoutUpdate) (*WorkoutUpdateResponse, error)
	Delete(ctx context.Context, id uint64) error
}
