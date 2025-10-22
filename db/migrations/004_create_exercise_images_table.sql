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
---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON exercise_images;

DROP INDEX IF EXISTS idx_exercise_images_exercise_id;
DROP INDEX IF EXISTS idx_exercise_images_exercise_id_order_index;
DROP INDEX IF EXISTS idx_exercise_images_hash;
DROP INDEX IF EXISTS idx_exercise_images_created_at;
DROP INDEX IF EXISTS idx_exercise_images_updated_at;

DROP TABLE IF EXISTS exercise_images;
