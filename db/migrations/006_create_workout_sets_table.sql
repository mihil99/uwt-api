CREATE TABLE IF NOT EXISTS workout_sets (
  id BIGSERIAL PRIMARY KEY,
  type set_type NOT NULL DEFAULT 'STRAIGHT',
  hash TEXT NOT NULL UNIQUE,
  set_information JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_workout_sets_hash ON workout_sets (hash);
CREATE INDEX IF NOT EXISTS idx_workout_sets_created_at ON workout_sets (created_at);
CREATE INDEX IF NOT EXISTS idx_workout_sets_updated_at ON workout_sets (updated_at);
CREATE INDEX IF NOT EXISTS idx_workout_sets_deleted_at ON workout_sets (deleted_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON workout_sets
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON workout_sets;

DROP INDEX IF EXISTS idx_workout_sets_hash;
DROP INDEX IF EXISTS idx_workout_sets_created_at;
DROP INDEX IF EXISTS idx_workout_sets_updated_at;
DROP INDEX IF EXISTS idx_workout_sets_deleted_at;

DROP TABLE IF EXISTS workout_sets;
