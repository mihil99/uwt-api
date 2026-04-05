ALTER TABLE tracked_workouts
ALTER COLUMN workout_id DROP NOT NULL;

---- create above / drop below ----

DELETE FROM tracked_workouts WHERE workout_id IS NULL;

ALTER TABLE tracked_workouts
ALTER COLUMN workout_id SET NOT NULL;

