CREATE TABLE IF NOT EXISTS WORKOUT_IMAGES (
  id BIGSERIAL PRIMARY KEY,
  workout_id BIGINT NOT NULL REFERENCES WORKOUTS(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  order_index SMALLINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_workout_images_workout_id ON WORKOUT_IMAGES (workout_id);
CREATE INDEX IF NOT EXISTS idx_workout_images_hash ON WORKOUT_IMAGES (hash);
CREATE INDEX IF NOT EXISTS idx_workout_images_created_at ON WORKOUT_IMAGES (created_at);
CREATE INDEX IF NOT EXISTS idx_workout_images_updated_at ON WORKOUT_IMAGES (updated_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON WORKOUT_IMAGES
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON WORKOUT_IMAGES;

DROP INDEX IF EXISTS idx_workout_images_workout_id;
DROP INDEX IF EXISTS idx_workout_images_hash;
DROP INDEX IF EXISTS idx_workout_images_created_at;
DROP INDEX IF EXISTS idx_workout_images_updated_at;

DROP TABLE IF EXISTS WORKOUT_IMAGES;
