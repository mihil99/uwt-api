-- Split workout set storage into:
-- 1) workout_sets_information (immutable, deduplicated by hash)
-- 2) workout_sets (mutable reference rows used by workout_items)

-- Remove FK while remapping tables.
ALTER TABLE IF EXISTS workout_items
DROP CONSTRAINT IF EXISTS workout_items_sets_id_fkey;

-- Rename the old table if this migration is applied on an existing schema.
DO $$
BEGIN
  IF to_regclass('public.workout_sets') IS NOT NULL
    AND to_regclass('public.workout_sets_information') IS NULL THEN
    ALTER TABLE workout_sets RENAME TO workout_sets_information;
  END IF;
END $$;

-- Ensure workout_sets_information exists for fresh databases.
CREATE TABLE IF NOT EXISTS workout_sets_information (
  id BIGSERIAL PRIMARY KEY,
  type set_type NOT NULL DEFAULT 'STRAIGHT',
  hash TEXT NOT NULL UNIQUE,
  set_information JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Add compatibility columns if table came from old workout_sets schema.
ALTER TABLE workout_sets_information ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NULL;
ALTER TABLE workout_sets_information ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL;

-- Remove old trigger from renamed table; workout_sets_information is immutable now.
DROP TRIGGER IF EXISTS set_updated_at ON workout_sets_information;

-- New mutable set reference table.
CREATE TABLE IF NOT EXISTS workout_sets (
  id BIGSERIAL PRIMARY KEY,
  set_information_id BIGINT NOT NULL REFERENCES workout_sets_information(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_workout_sets_set_information_id ON workout_sets(set_information_id);
CREATE INDEX IF NOT EXISTS idx_workout_sets_created_at ON workout_sets(created_at);
CREATE INDEX IF NOT EXISTS idx_workout_sets_updated_at ON workout_sets(updated_at);
CREATE INDEX IF NOT EXISTS idx_workout_sets_deleted_at ON workout_sets(deleted_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON workout_sets
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

-- Backfill one workout_set row per existing information row so IDs stay stable.
INSERT INTO workout_sets (id, set_information_id, created_at, updated_at, deleted_at)
SELECT
  wsi.id,
  wsi.id,
  wsi.created_at,
  COALESCE(wsi.updated_at, wsi.created_at),
  wsi.deleted_at
FROM workout_sets_information wsi
ON CONFLICT (id) DO NOTHING;

-- Ensure sequence is above manually inserted IDs.
SELECT setval(
  pg_get_serial_sequence('workout_sets', 'id'),
  COALESCE((SELECT MAX(id) FROM workout_sets), 1),
  true
);

-- Add FK from workout_items to the new workout_sets table.
ALTER TABLE IF EXISTS workout_items
ADD CONSTRAINT workout_items_sets_id_fkey
FOREIGN KEY (sets_id) REFERENCES workout_sets(id);

-- Replace old index names with explicit information-table index names.
DROP INDEX IF EXISTS idx_workout_sets_hash;
CREATE INDEX IF NOT EXISTS idx_workout_sets_information_hash ON workout_sets_information(hash);
CREATE INDEX IF NOT EXISTS idx_workout_sets_information_created_at ON workout_sets_information(created_at);

-- Remove mutable columns from immutable information table.
ALTER TABLE workout_sets_information DROP COLUMN IF EXISTS updated_at;
ALTER TABLE workout_sets_information DROP COLUMN IF EXISTS deleted_at;

---- create above / drop below ----

-- Remove FK to split schema first.
ALTER TABLE IF EXISTS workout_items
DROP CONSTRAINT IF EXISTS workout_items_sets_id_fkey;

-- Reintroduce legacy mutable columns expected by old single-table schema.
ALTER TABLE IF EXISTS workout_sets_information ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE IF EXISTS workout_sets_information ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL DEFAULT NULL;

-- Map workout_items back to deduplicated information IDs.
UPDATE workout_items wi
SET sets_id = ws.set_information_id
FROM workout_sets ws
WHERE wi.sets_id = ws.id;

DROP TRIGGER IF EXISTS set_updated_at ON workout_sets;
DROP INDEX IF EXISTS idx_workout_sets_set_information_id;
DROP INDEX IF EXISTS idx_workout_sets_created_at;
DROP INDEX IF EXISTS idx_workout_sets_updated_at;
DROP INDEX IF EXISTS idx_workout_sets_deleted_at;
DROP TABLE IF EXISTS workout_sets;

DROP INDEX IF EXISTS idx_workout_sets_information_hash;
DROP INDEX IF EXISTS idx_workout_sets_information_created_at;

-- Rename information table back to legacy workout_sets table.
DO $$
BEGIN
  IF to_regclass('public.workout_sets_information') IS NOT NULL
    AND to_regclass('public.workout_sets') IS NULL THEN
    ALTER TABLE workout_sets_information RENAME TO workout_sets;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_workout_sets_hash ON workout_sets(hash);
CREATE INDEX IF NOT EXISTS idx_workout_sets_created_at ON workout_sets(created_at);
CREATE INDEX IF NOT EXISTS idx_workout_sets_updated_at ON workout_sets(updated_at);
CREATE INDEX IF NOT EXISTS idx_workout_sets_deleted_at ON workout_sets(deleted_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON workout_sets
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

ALTER TABLE IF EXISTS workout_items
ADD CONSTRAINT workout_items_sets_id_fkey
FOREIGN KEY (sets_id) REFERENCES workout_sets(id);
