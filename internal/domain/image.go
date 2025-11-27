// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"context"
	"time"
)

// UserImage represents a user profile or avatar image.
type UserImage struct {
	Id        uint64     `db:"id"`
	Url       string     `db:"url"`
	Hash      string     `db:"hash"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
	UserId    uint64     `db:"user_id"`
}

// ExerciseImage represents an image associated with an exercise.
// Supports multiple images per exercise via OrderIndex.
type ExerciseImage struct {
	Id         uint64     `db:"id"`
	Url        string     `db:"url"`
	Hash       string     `db:"hash"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
	DeletedAt  *time.Time `db:"deleted_at"`
	ExerciseId uint64     `db:"exercise_id"`
	OrderIndex uint8      `db:"order_index"`
}

// WorkoutImage represents an image associated with a workout.
// Supports multiple images per workout via OrderIndex.
type WorkoutImage struct {
	Id         uint64     `db:"id"`
	Url        string     `db:"url"`
	Hash       string     `db:"hash"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
	DeletedAt  *time.Time `db:"deleted_at"`
	WorkoutId  uint64     `db:"workout_id"`
	OrderIndex uint8      `db:"order_index"`
}

type ImageRepository interface {
	Create(ctx context.Context)
}
