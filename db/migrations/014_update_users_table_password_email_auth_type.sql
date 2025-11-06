ALTER TABLE users
ADD email TEXT UNIQUE NULL DEFAULT NULL;

ALTER TABLE users
ADD password_hash TEXT NULL DEFAULT NULL;

CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
---- create above / drop below ----
DROP INDEX IF EXISTS idx_users_email;

ALTER TABLE users
DROP password_hash;

ALTER TABLE users
DROP email;
