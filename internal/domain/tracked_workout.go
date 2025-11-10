// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import "time"

// TrackedWorkout represents an active workout session for a user.
// Tracks the current status and links to the source workout template.
type TrackedWorkout struct {
	Id        uint64
	WorkoutId uint64
	UserId    uint64
	Status    TrackingStatus
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
