package domain

import "time"

type TrackedWorkout struct {
	Id        uint64
	WorkoutId uint64
	UserId    uint64
	Status    TrackingStatus
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
