CREATE TABLE TRACKED_WORKOUT_ITEMS (
  id BIGSERIAL PRIMARY KEY,
  tracked_workout_id BIGINT NOT NULL REFERENCES TRACKED_WORKOUTS (id),
  workout_item_id BIGINT NOT NULL REFERENCES WORKOUT_ITEMS (id),
  status tracking_status NOT NULL DEFAULT 'PLANNED',
  tracking_information JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_tracked_workout_id ON TRACKED_WORKOUT_ITEMS (tracked_workout_id);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_workout_item_id ON TRACKED_WORKOUT_ITEMS (workout_item_id);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_status ON TRACKED_WORKOUT_ITEMS (status);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_created_at ON TRACKED_WORKOUT_ITEMS (created_at);
CREATE INDEX IF NOT EXISTS idx_tracked_workout_items_updated_at ON TRACKED_WORKOUT_ITEMS (updated_at);


CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON TRACKED_WORKOUT_ITEMS
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON TRACKED_WORKOUT_ITEMS;

DROP INDEX IF EXISTS idx_tracked_workout_items_tracked_workout_id;
DROP INDEX IF EXISTS idx_tracked_workout_items_workout_item_id;
DROP INDEX IF EXISTS idx_tracked_workout_items_status;
DROP INDEX IF EXISTS idx_tracked_workout_items_created_at;
DROP INDEX IF EXISTS idx_tracked_workout_items_updated_at;

DROP TABLE IF EXISTS TRACKED_WORKOUT_ITEMS;
