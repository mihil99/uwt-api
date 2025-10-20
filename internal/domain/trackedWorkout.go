package domain

type TrackedWorkout struct {
	id        int
	WorkoutId int
	UserId    int
	Status    TrackingStatus
	TimeTracking
}
