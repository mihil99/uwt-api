CREATE TABLE IF NOT EXISTS workouts (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users (id),
  title TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_workouts_user_id ON workouts (user_id);
CREATE INDEX IF NOT EXISTS idx_workouts_created_at ON workouts (created_at);
CREATE INDEX IF NOT EXISTS idx_workouts_updated_at ON workouts (updated_at);
CREATE INDEX IF NOT EXISTS idx_workouts_deleted_at ON workouts (deleted_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON workouts
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON workouts;

DROP INDEX IF EXISTS idx_workouts_user_id;
DROP INDEX IF EXISTS idx_workouts_created_at;
DROP INDEX IF EXISTS idx_workouts_updated_at;
DROP INDEX IF EXISTS idx_workouts_deleted_at;

DROP TABLE IF EXISTS workouts;
