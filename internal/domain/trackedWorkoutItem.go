package domain

import "encoding/json"

// CREATE TABLE TRACKED_WORKOUT_ITEMS (
//   id BIGSERIAL PRIMARY KEY,
//   trackedWorkoutId BIGINT NOT NULL REFERENCES TRACKED_WORKOUTS (id),
//   workoutItemId BIGINT NOT NULL REFERENCES WORKOUT_ITEMS (id),
//   status tracking_status NOT NULL DEFAULT 'PLANNED',
//   trackingInformation JSONB NOT NULL,
//   createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
//   updatedAtAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
// );

type TrackedWorkoutItem struct {
	Id                  int
	TrackedWorkoutId    int
	WorkoutItemId       int
	Status              TrackingStatus
	TrackingInformation json.RawMessage
	TimeTracking
}
