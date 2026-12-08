ALTER TABLE tracked_workouts
  ADD COLUMN IF NOT EXISTS as_planned BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE tracked_workout_items
  ADD COLUMN IF NOT EXISTS as_planned BOOLEAN NOT NULL DEFAULT TRUE;

---- create above / drop below ----

ALTER TABLE tracked_workout_items
  DROP COLUMN IF EXISTS as_planned;

ALTER TABLE tracked_workouts
  DROP COLUMN IF EXISTS as_planned;
