package domain

type TrackedWorkout struct {
	Id        uint64
	WorkoutId uint64
	UserId    uint64
	Status    TrackingStatus
	TimeStamps
}
