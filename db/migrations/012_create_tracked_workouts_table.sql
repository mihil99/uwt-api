CREATE TABLE IF NOT EXISTS tracked_workouts (
  id BIGSERIAL PRIMARY KEY,
  workout_id BIGINT NOT NULL REFERENCES workouts (id),
  user_id BIGINT NOT NULL REFERENCES users (id),
  status tracking_status NOT NULL DEFAULT 'PLANNED',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_tracked_workouts_workout_id ON tracked_workouts (workout_id);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_user_id ON tracked_workouts (user_id);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_status ON tracked_workouts (status);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_created_at ON tracked_workouts (created_at);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_updated_at ON tracked_workouts (updated_at);
CREATE INDEX IF NOT EXISTS idx_tracked_workouts_deleted_at ON tracked_workouts (deleted_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON tracked_workouts
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON tracked_workouts;

DROP INDEX IF EXISTS idx_tracked_workouts_workout_id;
DROP INDEX IF EXISTS idx_tracked_workouts_user_id;
DROP INDEX IF EXISTS idx_tracked_workouts_status;
DROP INDEX IF EXISTS idx_tracked_workouts_created_at;
DROP INDEX IF EXISTS idx_tracked_workouts_updated_at;
DROP INDEX IF EXISTS idx_tracked_workouts_deleted_at;

DROP TABLE IF EXISTS tracked_workouts;
