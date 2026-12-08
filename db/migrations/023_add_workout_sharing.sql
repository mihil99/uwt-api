ALTER TABLE workouts
  ADD COLUMN IF NOT EXISTS is_public BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_workouts_public_created_at
  ON workouts (created_at DESC, id DESC)
  WHERE is_public = TRUE AND deleted_at IS NULL;

---- create above / drop below ----

DROP INDEX IF EXISTS idx_workouts_public_created_at;

ALTER TABLE workouts
  DROP COLUMN IF EXISTS is_public;
