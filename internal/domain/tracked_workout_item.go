// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"encoding/json"
	"time"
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
