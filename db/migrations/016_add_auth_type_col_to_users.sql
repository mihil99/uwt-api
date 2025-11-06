ALTER TABLE users
ADD auth_type auth_type NOT NULL DEFAULT 'BASIC';

CREATE INDEX IF NOT EXISTS idx_users_auth_type ON users (auth_type);
---- create above / drop below ----
DROP INDEX IF EXISTS idx_users_auth_type;

ALTER TABLE users;
DROP auth_type
