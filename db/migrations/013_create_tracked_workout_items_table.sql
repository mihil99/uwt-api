CREATE TABLE tracked_workout_items (
  id BIGSERIAL PRIMARY KEY,
  tracked_workout_id BIGINT NOT NULL REFERENCES tracked_workouts (id),
  workout_item_id BIGINT NOT NULL REFERENCES workout_items (id),
  status tracking_status NOT NULL DEFAULT 'PLANNED',
  tracking_information JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);


CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_tracked_workout_id ON tracked_workout_items (tracked_workout_id);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_workout_item_id ON tracked_workout_items (workout_item_id);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_status ON tracked_workout_items (status);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_created_at ON tracked_workout_items (created_at);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_updated_at ON tracked_workout_items (updated_at);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_deleted_at ON tracked_workout_items (deleted_at);


CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON tracked_workout_items
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON tracked_workout_items;

DROP INDEX IF EXISTS idx_tracked_workout_items_tracked_workout_id;
DROP INDEX IF EXISTS idx_tracked_workout_items_workout_item_id;
DROP INDEX IF EXISTS idx_tracked_workout_items_status;
DROP INDEX IF EXISTS idx_tracked_workout_items_created_at;
DROP INDEX IF EXISTS idx_tracked_workout_items_updated_at;
DROP INDEX IF EXISTS idx_tracked_workout_items_deleted_at;

DROP TABLE IF EXISTS tracked_workout_items;
