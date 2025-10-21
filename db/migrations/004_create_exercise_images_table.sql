CREATE TABLE IF NOT EXISTS EXERCISE_IMAGES (
  id BIGSERIAL PRIMARY KEY,
  exercise_id BIGINT NOT NULL REFERENCES EXERCISES(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  order_index SMALLINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_exercise_images_exercise_id ON EXERCISE_IMAGES (exercise_id);
CREATE INDEX IF NOT EXISTS idx_exercise_images_hash ON EXERCISE_IMAGES (hash);
CREATE INDEX IF NOT EXISTS idx_exercise_images_created_at ON EXERCISE_IMAGES (created_at);
CREATE INDEX IF NOT EXISTS idx_exercise_images_updated_at ON EXERCISE_IMAGES (updated_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON EXERCISE_IMAGES
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();
---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON EXERCISE_IMAGES;

DROP INDEX IF EXISTS idx_exercise_images_exercise_id;
DROP INDEX IF EXISTS idx_exercise_images_hash;
DROP INDEX IF EXISTS idx_exercise_images_created_at;
DROP INDEX IF EXISTS idx_exercise_images_updated_at;

DROP TABLE IF EXISTS EXERCISE_IMAGES;
