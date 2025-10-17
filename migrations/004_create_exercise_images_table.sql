CREATE TABLE EXERCISE_IMAGES (
  id BIGSERIAL PRIMARY KEY,
  exerciseId BIGINT NOT NULL REFERENCES EXERCISES(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  orderIndex SMALLINT NOT NULL,
  createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updatedAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_exercise_images_exerciseId ON EXERCISE_IMAGES (exerciseId);
CREATE INDEX IF NOT EXISTS idx_exercise_images_hash ON EXERCISE_IMAGES (hash);
CREATE INDEX IF NOT EXISTS idx_exercise_images_createdAt ON EXERCISE_IMAGES (createdAt);
CREATE INDEX IF NOT EXISTS idx_exercise_images_updatedAt ON EXERCISE_IMAGES (updatedAt);

CREATE TRIGGER set_updatedAt
BEFORE UPDATE ON EXERCISE_IMAGES
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();
---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updatedAt ON EXERCISE_IMAGES;

DROP INDEX IF EXISTS idx_exercise_images_exerciseId;
DROP INDEX IF EXISTS idx_exercise_images_hash;
DROP INDEX IF EXISTS idx_exercise_images_createdAt;
DROP INDEX IF EXISTS idx_exercise_images_updatedAt;

DROP TABLE IF EXISTS EXERCISE_IMAGES;
