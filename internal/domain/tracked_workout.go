package domain

type TrackedWorkout struct {
	id        uint
	WorkoutId uint
	UserId    uint
	Status    TrackingStatus
	TimeTracking
}
