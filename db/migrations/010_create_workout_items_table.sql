CREATE TABLE IF NOT EXISTS workout_items (
  id BIGSERIAL PRIMARY KEY,
  workout_id BIGINT NOT NULL REFERENCES WORKOUTS(id),
  exercise1_id BIGINT NOT NULL REFERENCES EXERCISES(id),
  exercise2_id BIGINT NULL REFERENCES EXERCISES(id),
  exercise3_id BIGINT NULL REFERENCES EXERCISES(id),
  order_index SMALLINT NOT NULL,
  sets_id BIGINT NOT NULL REFERENCES WORKOUT_SETS(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_workout_items_workout_id ON workout_items(workout_id);
CREATE INDEX IF NOT EXISTS idx_workout_items_exercise1_id ON workout_items(exercise1_id);
CREATE INDEX IF NOT EXISTS idx_workout_items_setsId ON workout_items(sets_id);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON workout_items
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON workout_items;

DROP INDEX IF EXISTS idx_workout_items_workout_id;
DROP INDEX IF EXISTS idx_workout_items_exercise1_id;

DROP TABLE IF EXISTS workout_items;
