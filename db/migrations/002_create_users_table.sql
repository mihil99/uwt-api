CREATE TABLE IF NOT EXISTS USERS(
  id BIGSERIAL PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_created_at ON USERS (created_at);
CREATE INDEX IF NOT EXISTS idx_users_updated_at ON USERS (updated_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON USERS
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON USERS;

DROP INDEX IF EXISTS idx_users_created_at;
DROP INDEX IF EXISTS idx_users_updated_at;

DROP TABLE IF EXISTS USERS;
