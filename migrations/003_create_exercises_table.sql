CREATE TABLE EXERCISES (
    id BIGSERIAL PRIMARY KEY,
    userId BIGINT REFERENCES USERS(id),
    title TEXT NOT NULL,
    description TEXT,
    userSourced BOOLEAN NOT NULL DEFAULT FALSE,
    createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updatedAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_exercises_userId ON EXERCISES (userId);
CREATE INDEX IF NOT EXISTS idx_exercises_createdAt ON EXERCISES (createdAt);
CREATE INDEX IF NOT EXISTS idx_exercises_updatedAt ON EXERCISES (updatedAt);

CREATE TRIGGER set_updatedAt
BEFORE UPDATE ON EXERCISES
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updatedAt ON EXERCISES;

DROP INDEX IF EXISTS idx_exercises_userId;
DROP INDEX IF EXISTS idx_exercises_createdAt;
DROP INDEX IF EXISTS idx_exercises_updatedAt;


DROP TABLE EXERCISES;
