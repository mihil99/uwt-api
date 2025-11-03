package domain

import (
	"encoding/json"
	"time"
)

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
