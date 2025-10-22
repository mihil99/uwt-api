CREATE TABLE IF NOT EXISTS user_images (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_user_images_user_id ON user_images (user_id);
CREATE INDEX IF NOT EXISTS idx_user_images_hash ON user_images (hash);
CREATE INDEX IF NOT EXISTS idx_user_images_created_at ON user_images (created_at);
CREATE INDEX IF NOT EXISTS idx_user_images_updated_at ON user_images (updated_at);
CREATE INDEX IF NOT EXISTS idx_user_images_deleted_at ON user_images (deleted_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON user_images
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON user_images;

DROP INDEX IF EXISTS idx_user_images_user_id;
DROP INDEX IF EXISTS idx_user_images_hash;
DROP INDEX IF EXISTS idx_user_images_created_at;
DROP INDEX IF EXISTS idx_user_images_updated_at;
DROP INDEX IF EXISTS idx_user_images_deleted_at;

DROP TABLE IF EXISTS user_images;
