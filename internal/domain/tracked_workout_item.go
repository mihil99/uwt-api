// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"encoding/json"
	"time"
)

// TrackedWorkoutItem represents an individual exercise being tracked within a workout session.
// TrackingInformation is stored as JSON for flexible tracking data (reps, weight, etc.).
type TrackedWorkoutItem struct {
	Id                  uint64
	TrackedWorkoutId    uint64
	WorkoutItemId       uint64
	Status              TrackingStatus
	TrackingInformation json.RawMessage
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           *time.Time
}
