CREATE TABLE IF NOT EXISTS exercises (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES USERS(id),
    title TEXT NOT NULL CHECK(title!=''),
    description TEXT,
    user_sourced BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT user_sourced_requires_user_id
      CHECK ((user_sourced = false AND user_id IS NULL) OR (user_sourced = true AND user_sourced IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS idx_exercises_user_id ON exercises (user_id);
CREATE INDEX IF NOT EXISTS idx_exercises_created_at ON exercises (created_at);
CREATE INDEX IF NOT EXISTS idx_exercises_updated_at ON exercises (updated_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON exercises
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON exercises;

DROP INDEX IF EXISTS idx_exercises_user_id;
DROP INDEX IF EXISTS idx_exercises_created_at;
DROP INDEX IF EXISTS idx_exercises_updated_at;


DROP TABLE exercises;
