CREATE TABLE USERS (
  id BIGSERIAL PRIMARY KEY,
  createdAt TIMESTAMPTZ NOT NULL,
  updatedAt TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_users_createdAt ON USERS (createdAt);
CREATE INDEX IF NOT EXISTS idx_users_updatedAt ON USERS (updatedAt);

CREATE TRIGGER set_updatedAt
BEFORE UPDATE ON USERS
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updatedAt ON USERS

DROP INDEX IF EXISTS idx_users_createdAt;
DROP INDEX IF EXISTS idx_users_updatedAt;

DROP TABLE IF EXISTS USERS;
