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

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON workout_images;

DROP INDEX IF EXISTS idx_workout_images_workout_id;
DROP INDEX IF EXISTS idx_workout_images_workout_id_order_index;
DROP INDEX IF EXISTS idx_workout_images_hash;
DROP INDEX IF EXISTS idx_workout_images_created_at;
DROP INDEX IF EXISTS idx_workout_images_updated_at;
DROP INDEX IF EXISTS idx_workout_images_deleted_at;

DROP TABLE IF EXISTS workout_images;
