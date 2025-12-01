-- Create image_type enum
DO $$ BEGIN
  CREATE TYPE image_type AS ENUM (
    'UNKNOWN',
    'USER',
    'EXERCISE',
    'WORKOUT'
  );
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- Create unified images table
CREATE TABLE IF NOT EXISTS images (
  id BIGSERIAL PRIMARY KEY,
  type image_type NOT NULL,
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,

  -- Polymorphic foreign keys (only one should be set based on type)
  user_id BIGINT REFERENCES users(id),
  exercise_id BIGINT REFERENCES exercises(id),
  workout_id BIGINT REFERENCES workouts(id),

  order_index SMALLINT NOT NULL DEFAULT 0,

  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

-- Check constraints to ensure only appropriate foreign key is set per type
ALTER TABLE images ADD CONSTRAINT chk_user_image
  CHECK (type != 'USER' OR (user_id IS NOT NULL AND exercise_id IS NULL AND workout_id IS NULL));

ALTER TABLE images ADD CONSTRAINT chk_exercise_image
  CHECK (type != 'EXERCISE' OR (exercise_id IS NOT NULL AND user_id IS NULL AND workout_id IS NULL));

ALTER TABLE images ADD CONSTRAINT chk_workout_image
  CHECK (type != 'WORKOUT' OR (workout_id IS NOT NULL AND user_id IS NULL AND exercise_id IS NULL));

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_images_type ON images (type);
CREATE INDEX IF NOT EXISTS idx_images_user_id ON images (user_id);
CREATE INDEX IF NOT EXISTS idx_images_exercise_id ON images (exercise_id);
CREATE INDEX IF NOT EXISTS idx_images_workout_id ON images (workout_id);
CREATE INDEX IF NOT EXISTS idx_images_exercise_id_order_index ON images (exercise_id, order_index);
CREATE INDEX IF NOT EXISTS idx_images_workout_id_order_index ON images (workout_id, order_index);
CREATE INDEX IF NOT EXISTS idx_images_hash ON images (hash);
CREATE INDEX IF NOT EXISTS idx_images_created_at ON images (created_at);
CREATE INDEX IF NOT EXISTS idx_images_updated_at ON images (updated_at);
CREATE INDEX IF NOT EXISTS idx_images_deleted_at ON images (deleted_at);

-- Add updated_at trigger
CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON images
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

-- Migrate data from user_images
INSERT INTO images (type, url, hash, user_id, order_index, created_at, updated_at, deleted_at)
SELECT 'USER'::image_type, url, hash, user_id, 0, created_at, updated_at, deleted_at
FROM user_images;

-- Migrate data from exercise_images
INSERT INTO images (type, url, hash, exercise_id, order_index, created_at, updated_at, deleted_at)
SELECT 'EXERCISE'::image_type, url, hash, exercise_id, order_index, created_at, updated_at, deleted_at
FROM exercise_images;

-- Migrate data from workout_images
INSERT INTO images (type, url, hash, workout_id, order_index, created_at, updated_at, deleted_at)
SELECT 'WORKOUT'::image_type, url, hash, workout_id, order_index, created_at, updated_at, deleted_at
FROM workout_images;

-- Drop old tables
DROP TABLE IF EXISTS user_images;
DROP TABLE IF EXISTS exercise_images;
DROP TABLE IF EXISTS workout_images;

---- create above / drop below ----

-- Recreate user_images table
CREATE TABLE IF NOT EXISTS user_images (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_user_images_user_id ON user_images (user_id);
CREATE INDEX IF NOT EXISTS idx_user_images_hash ON user_images (hash);
CREATE INDEX IF NOT EXISTS idx_user_images_created_at ON user_images (created_at);
CREATE INDEX IF NOT EXISTS idx_user_images_updated_at ON user_images (updated_at);
CREATE INDEX IF NOT EXISTS idx_user_images_deleted_at ON user_images (deleted_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON user_images
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

-- Recreate exercise_images table
CREATE TABLE IF NOT EXISTS exercise_images (
  id BIGSERIAL PRIMARY KEY,
  exercise_id BIGINT NOT NULL REFERENCES exercises(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  order_index SMALLINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_exercise_images_exercise_id ON exercise_images (exercise_id);
CREATE INDEX IF NOT EXISTS idx_exercise_images_exercise_id_order_index ON exercise_images (exercise_id, order_index);
CREATE INDEX IF NOT EXISTS idx_exercise_images_hash ON exercise_images (hash);
CREATE INDEX IF NOT EXISTS idx_exercise_images_created_at ON exercise_images (created_at);
CREATE INDEX IF NOT EXISTS idx_exercise_images_updated_at ON exercise_images (updated_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON exercise_images
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

-- Recreate workout_images table
CREATE TABLE IF NOT EXISTS workout_images (
  id BIGSERIAL PRIMARY KEY,
  workout_id BIGINT NOT NULL REFERENCES workouts(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  order_index SMALLINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_workout_images_workout_id ON workout_images (workout_id);
CREATE INDEX IF NOT EXISTS idx_workout_images_workout_id_order_index ON workout_images (workout_id, order_index);
CREATE INDEX IF NOT EXISTS idx_workout_images_hash ON workout_images (hash);
CREATE INDEX IF NOT EXISTS idx_workout_images_created_at ON workout_images (created_at);
CREATE INDEX IF NOT EXISTS idx_workout_images_updated_at ON workout_images (updated_at);
CREATE INDEX IF NOT EXISTS idx_workout_images_deleted_at ON workout_images (deleted_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON workout_images
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

-- Migrate data back from unified images table
INSERT INTO user_images (url, hash, user_id, created_at, updated_at, deleted_at)
SELECT url, hash, user_id, created_at, updated_at, deleted_at
FROM images
WHERE type = 'USER'::image_type;

INSERT INTO exercise_images (url, hash, exercise_id, order_index, created_at, updated_at, deleted_at)
SELECT url, hash, exercise_id, order_index, created_at, updated_at, deleted_at
FROM images
WHERE type = 'EXERCISE'::image_type;

INSERT INTO workout_images (url, hash, workout_id, order_index, created_at, updated_at, deleted_at)
SELECT url, hash, workout_id, order_index, created_at, updated_at, deleted_at
FROM images
WHERE type = 'WORKOUT'::image_type;

-- Drop unified table
DROP TRIGGER IF EXISTS set_updated_at ON images;

DROP INDEX IF EXISTS idx_images_type;
DROP INDEX IF EXISTS idx_images_user_id;
DROP INDEX IF EXISTS idx_images_exercise_id;
DROP INDEX IF EXISTS idx_images_workout_id;
DROP INDEX IF EXISTS idx_images_exercise_id_order_index;
DROP INDEX IF EXISTS idx_images_workout_id_order_index;
DROP INDEX IF EXISTS idx_images_hash;
DROP INDEX IF EXISTS idx_images_created_at;
DROP INDEX IF EXISTS idx_images_updated_at;
DROP INDEX IF EXISTS idx_images_deleted_at;

DROP TABLE IF EXISTS images;

-- Drop image_type enum
DROP TYPE IF EXISTS image_type;
