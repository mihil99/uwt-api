CREATE TABLE IF NOT EXISTS workout_items (
  id BIGSERIAL PRIMARY KEY,
  workout_id BIGINT NOT NULL REFERENCES workouts(id),
  exercise1_id BIGINT NOT NULL REFERENCES exercises(id),
  exercise2_id BIGINT NULL REFERENCES exercises(id),
  exercise3_id BIGINT NULL REFERENCES exercises(id),
  order_index SMALLINT NOT NULL,
  sets_id BIGINT NOT NULL REFERENCES workout_sets(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_workout_items_workout_id ON workout_items(workout_id);
CREATE INDEX IF NOT EXISTS idx_workout_items_workout_id_order_index ON workout_items(workout_id, order_index);
CREATE INDEX IF NOT EXISTS idx_workout_items_exercise1_id ON workout_items(exercise1_id);
CREATE INDEX IF NOT EXISTS idx_workout_items_exercise2_id ON workout_items(exercise2_id);
CREATE INDEX IF NOT EXISTS idx_workout_items_exercise3_id ON workout_items(exercise3_id);
CREATE INDEX IF NOT EXISTS idx_workout_items_setsId ON workout_items(sets_id);
CREATE INDEX IF NOT EXISTS idx_workout_items_created_at ON workout_items(created_at);
CREATE INDEX IF NOT EXISTS idx_workout_items_updated_at ON workout_items(updated_at);
CREATE INDEX IF NOT EXISTS idx_workout_items_deleted_at ON workout_items(deleted_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON workout_items
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON workout_items;

DROP INDEX IF EXISTS idx_workout_items_workout_id;
DROP INDEX IF EXISTS idx_workout_items_workout_id_order_index;
DROP INDEX IF EXISTS idx_workout_items_exercise1_id;
DROP INDEX IF EXISTS idx_workout_items_exercise2_id;
DROP INDEX IF EXISTS idx_workout_items_exercise3_id;
DROP INDEX IF EXISTS idx_workout_items_setsId;
DROP INDEX IF EXISTS idx_workout_items_created_at;
DROP INDEX IF EXISTS idx_workout_items_updated_at;
DROP INDEX IF EXISTS idx_workout_items_deleted_at;

DROP TABLE IF EXISTS workout_items;
