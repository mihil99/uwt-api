// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import "time"

// TrackedWorkout represents an active workout session for a user.
// Tracks the current status and links to the source workout template.
type TrackedWorkout struct {
	Id        uint64         `db:"id"`
	WorkoutId uint64         `db:"workout_id"`
	UserId    uint64         `db:"user_id"`
	Status    TrackingStatus `db:"status"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt time.Time      `db:"updated_at"`
	DeletedAt *time.Time     `db:"deleted_at"`
}
