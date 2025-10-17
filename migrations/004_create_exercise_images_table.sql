CREATE TABLE EXERCISES_IMAGES (
  id BIGSERIAL PRIMARY KEY,
  exerciseId BIGINT NOT NULL REFERENCES EXERCISES(id),
  url TEXT NOT NULL UNIQUE,
  index SMALLINT NOT NULL,
  hash TEXT NOT NULL UNIQUE,
  createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updatedAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_exercises_images_exerciseId ON EXERCISES_IMAGES (exerciseId);
CREATE INDEX IF NOT EXISTS idx_exercises_images_hash ON EXERCISES_IMAGES (hash);
CREATE INDEX IF NOT EXISTS idx_exercises_images_createdAt ON EXERCISES_IMAGES (createdAt);
CREATE INDEX IF NOT EXISTS idx_exercises_images_updatedAt ON EXERCISES_IMAGES (updatedAt);

CREATE TRIGGER set_updatedAt
BEFORE UPDATE ON EXERCISES_IMAGES
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();
---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updatedAt ON EXERCISES_IMAGES;

DROP INDEX IF EXISTS idx_exercises_images_exerciseId;
DROP INDEX IF EXISTS idx_exercises_images_hash;
DROP INDEX IF EXISTS idx_exercises_images_createdAt;
DROP INDEX IF EXISTS idx_exercises_images_updatedAt;

DROP TABLE IF EXISTS EXERCISES_IMAGES;
