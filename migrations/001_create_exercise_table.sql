CREATE TABLE EXERCISES (
    id BIGSERIAL PRIMARY KEY,
    userId BIGINT,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    userSourced BOOLEAN NOT NULL DEFAULT FALSE,
    createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updatedAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_exercises_userId ON EXERCISES (userId);
CREATE INDEX IF NOT EXISTS idx_exercises_createdAt ON EXERCISES (createdAt);
CREATE INDEX IF NOT EXISTS idx_exercises_updatedAt ON EXERCISES (updatedAt);

---- create above / drop below ----

DROP INDEX IF EXISTS idx_exercises_userId;
DROP INDEX IF EXISTS idx_exercises_createdAt;
DROP INDEX IF EXISTS idx_exercises_updatedAt;

DROP TABLE EXERCISES;
