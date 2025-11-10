// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import "time"

// BaseImage contains common fields for all image types.
type BaseImage struct {
	Id        uint64
	Url       string
	Hash      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// UserImage represents a user profile or avatar image.
type UserImage struct {
	BaseImage
	UserId uint64
}

// ExerciseImage represents an image associated with an exercise.
// Supports multiple images per exercise via OrderIndex.
type ExerciseImage struct {
	BaseImage
	ExerciseId uint64
	OrderIndex uint8
}

// WorkoutImage represents an image associated with a workout.
// Supports multiple images per workout via OrderIndex.
type WorkoutImage struct {
	BaseImage
	WorkoutId  uint64
	OrderIndex uint8
}
