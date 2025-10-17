CREATE TABLE WORKOUT_SETS (
  id BIGSERIAL PRIMARY KEY,
  hash TEXT NOT NULL,
  type set_type NOT NULL,
  setInformation JSONB NOT NULL,
  createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updatedAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sets_hash ON WORKOUT_SETS (hash);
CREATE INDEX IF NOT EXISTS idx_sets_createdAt ON WORKOUT_SETS (createdAt);
CREATE INDEX IF NOT EXISTS idx_sets_updatedAt ON WORKOUT_SETS (updatedAt);

CREATE TRIGGER set_updatedAt
BEFORE UPDATE ON WORKOUT_SETS
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updatedAt ON WORKOUT_SETS;

DROP INDEX IF EXISTS idx_workout_sets_hash;
DROP INDEX IF EXISTS idx_workout_sets_createdAt;
DROP INDEX IF EXISTS idx_workout_sets_updatedAt;

DROP TABLE IF EXISTS WORKOUT_SETS;
