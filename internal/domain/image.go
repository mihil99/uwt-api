// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"context"
	"time"
)

// Image represents an image asset linked to a user, exercise, or workout.
type Image struct {
	Id         uint64     `db:"id"`
	Type       ImageType  `db:"type"`
	Url        string     `db:"url"`
	Hash       string     `db:"hash"`
	UserId     uint64     `db:"user_id"`
	ExerciseId uint64     `db:"exercise_id"`
	WorkoutId  uint64     `db:"workout_id"`
	OrderIndex *uint8     `db:"order_index"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
	DeletedAt  *time.Time `db:"deleted_at"`
}

// ImageRepository defines data access operations for image entities.
type ImageRepository interface {
	// Create stores a new image in persistent storage.
	Create(ctx context.Context)
}
