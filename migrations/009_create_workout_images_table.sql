CREATE TABLE WORKOUT_IMAGES (
  id BIGSERIAL PRIMARY KEY,
  workoutId BIGINT NOT NULL REFERENCES WORKOUTS(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  orderIndex SMALLINT NOT NULL,
  createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updatedAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_workout_images_workoutId ON WORKOUT_IMAGES (workoutId);
CREATE INDEX IF NOT EXISTS idx_workout_images_hash ON WORKOUT_IMAGES (hash);
CREATE INDEX IF NOT EXISTS idx_workout_images_createdAt ON WORKOUT_IMAGES (createdAt);
CREATE INDEX IF NOT EXISTS idx_workout_images_updatedAt ON WORKOUT_IMAGES (updatedAt);

CREATE TRIGGER set_updatedAt
BEFORE UPDATE ON WORKOUT_IMAGES
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updatedAt ON WORKOUT_IMAGES;

DROP INDEX IF EXISTS idx_workout_images_workoutId;
DROP INDEX IF EXISTS idx_workout_images_hash;
DROP INDEX IF EXISTS idx_workout_images_createdAt;
DROP INDEX IF EXISTS idx_workout_images_updatedAt;

DROP TABLE IF EXISTS WORKOUT_IMAGES;
