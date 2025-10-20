CREATE TABLE IF NOT EXISTS TRACKED_WORKOUTS (
  id BIGSERIAL PRIMARY KEY,
  workoutId BIGINT NOT NULL REFERENCES WORKOUTS (id),
  userId BIGINT NOT NULL REFERENCES USERS (id),
  status tracking_status NOT NULL DEFAULT 'PLANNED',
  createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updatedAtAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tracked_workouts_workoutId ON TRACKED_WORKOUTS (workoutId);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_userId ON TRACKED_WORKOUTS (userId);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_createdAt ON TRACKED_WORKOUTS (createdAt);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_updatedAt ON TRACKED_WORKOUTS (createdAt);

CREATE OR REPLACE TRIGGER set_updatedAt
BEFORE UPDATE ON TRACKED_WORKOUTS
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updatedAt ON TRACKED_WORKOUTS;

DROP INDEX IF EXISTS idx_tracked_workouts_workoutId;
DROP INDEX IF EXISTS idx_tracked_workouts_userId;
DROP INDEX IF EXISTS idx_tracked_workouts_createdAt;
DROP INDEX IF EXISTS idx_tracked_workouts_updatedAt;

DROP TABLE IF EXISTS TRACKED_WORKOUTS;
