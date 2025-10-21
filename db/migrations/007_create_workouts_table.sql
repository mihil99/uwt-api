CREATE TABLE IF NOT EXISTS WORKOUTS (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES USERS (id),
  title TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_workouts_user_id ON WORKOUTS (user_id);
CREATE INDEX IF NOT EXISTS idx_workouts_created_at ON WORKOUTS (created_at);
CREATE INDEX IF NOT EXISTS idx_workouts_updated_at ON WORKOUTS (updated_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON WORKOUTS
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON WORKOUTS;

DROP INDEX IF EXISTS idx_workouts_user_id;
DROP INDEX IF EXISTS idx_workouts_created_at;
DROP INDEX IF EXISTS idx_workouts_updated_at;

DROP TABLE IF EXISTS WORKOUTS;
