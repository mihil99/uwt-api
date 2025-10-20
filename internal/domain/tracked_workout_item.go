package domain

import "encoding/json"

type TrackedWorkoutItem struct {
	Id                  uint
	TrackedWorkoutId    uint
	WorkoutItemId       uint
	Status              TrackingStatus
	TrackingInformation json.RawMessage
	TimeTracking
}
