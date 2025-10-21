CREATE TABLE IF NOT EXISTS USER_IMAGES (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES USERS(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_images_user_id ON USER_IMAGES (user_id);
CREATE INDEX IF NOT EXISTS idx_user_images_hash ON USER_IMAGES (hash);
CREATE INDEX IF NOT EXISTS idx_user_images_created_at ON USER_IMAGES (created_at);
CREATE INDEX IF NOT EXISTS idx_user_images_updated_at ON USER_IMAGES (updated_at);

CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON USER_IMAGES
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();

---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updated_at ON USER_IMAGES;

DROP INDEX IF EXISTS idx_user_images_user_id;
DROP INDEX IF EXISTS idx_user_images_hash;
DROP INDEX IF EXISTS idx_user_images_created_at;
DROP INDEX IF EXISTS idx_user_images_updated_at;

DROP TABLE IF EXISTS USER_IMAGES;
