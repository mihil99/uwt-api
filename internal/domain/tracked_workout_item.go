package domain

import "encoding/json"

type TrackedWorkoutItem struct {
	Id                  uint64
	TrackedWorkoutId    uint64
	WorkoutItemId       uint64
	Status              TrackingStatus
	TrackingInformation json.RawMessage
	TimeStamps
}
