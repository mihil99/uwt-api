CREATE TABLE IF NOT EXISTS WORKOUT_SETS (
  id BIGSERIAL PRIMARY KEY,
  type set_type NOT NULL DEFAULT 'STRAIGHT',
  hash TEXT NOT NULL UNIQUE,
  set_information JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_workout_sets_hash ON WORKOUT_SETS (hash);
CREATE INDEX IF NOT EXISTS idx_workout_sets_created_at ON WORKOUT_SETS (created_at);
CREATE INDEX IF NOT EXISTS idx_workout_sets_updated_at ON WORKOUT_SETS (updated_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON WORKOUT_SETS
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON WORKOUT_SETS;

DROP INDEX IF EXISTS idx_workout_sets_hash;
DROP INDEX IF EXISTS idx_workout_sets_created_at;
DROP INDEX IF EXISTS idx_workout_sets_updated_at;

DROP TABLE IF EXISTS WORKOUT_SETS;
