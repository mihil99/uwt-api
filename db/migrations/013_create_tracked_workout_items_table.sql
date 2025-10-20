CREATE TABLE TRACKED_WORKOUT_ITEMS (
  id BIGSERIAL PRIMARY KEY,
  trackedWorkoutId BIGINT NOT NULL REFERENCES TRACKED_WORKOUTS (id),
  workoutItemId BIGINT NOT NULL REFERENCES WORKOUT_ITEMS (id),
  status tracking_status NOT NULL DEFAULT 'PLANNED',
  trackingInformation JSONB NOT NULL,
  createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updatedAtAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_trackedWorkoutId ON TRACKED_WORKOUT_ITEMS (trackedWorkoutId);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_workoutItemId ON TRACKED_WORKOUT_ITEMS (workoutItemId);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_status ON TRACKED_WORKOUT_ITEMS (status);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_createdAt ON TRACKED_WORKOUT_ITEMS (createdAt);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_updatedAt ON TRACKED_WORKOUT_ITEMS (createdAt);


CREATE OR REPLACE TRIGGER set_updatedAt
BEFORE UPDATE ON TRACKED_WORKOUT_ITEMS
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updatedAt ON TRACKED_WORKOUT_ITEMS;

DROP INDEX IF EXISTS idx_tracked_workout_items_trackedWorkoutId;
DROP INDEX IF EXISTS idx_tracked_workout_items_workoutItemId;
DROP INDEX IF EXISTS idx_tracked_workout_items_status;
DROP INDEX IF EXISTS idx_tracked_workout_items_createdAt;
DROP INDEX IF EXISTS idx_tracked_workout_items_updatedAt;

DROP TABLE IF EXISTS TRACKED_WORKOUT_ITEMS;
