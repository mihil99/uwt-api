CREATE TABLE IF NOT EXISTS TRACKED_WORKOUTS (
  id BIGSERIAL PRIMARY KEY,
  workout_id BIGINT NOT NULL REFERENCES WORKOUTS (id),
  user_id BIGINT NOT NULL REFERENCES USERS (id),
  status tracking_status NOT NULL DEFAULT 'PLANNED',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tracked_workouts_workout_id ON TRACKED_WORKOUTS (workout_id);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_user_id ON TRACKED_WORKOUTS (user_id);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_created_at ON TRACKED_WORKOUTS (created_at);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_updated_at ON TRACKED_WORKOUTS (updated_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON TRACKED_WORKOUTS
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON TRACKED_WORKOUTS;

DROP INDEX IF EXISTS idx_tracked_workouts_workout_id;
DROP INDEX IF EXISTS idx_tracked_workouts_user_id;
DROP INDEX IF EXISTS idx_tracked_workouts_created_at;
DROP INDEX IF EXISTS idx_tracked_workouts_updated_at;

DROP TABLE IF EXISTS TRACKED_WORKOUTS;
