CREATE TABLE USER_IMAGES (
  id BIGSERIAL PRIMARY KEY,
  userId BIGINT NOT NULL REFERENCES USERS(id),
  url TEXT NOT NULL UNIQUE,
  hash TEXT NOT NULL UNIQUE,
  createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updatedAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_images_userId ON USER_IMAGES (userId);
CREATE INDEX IF NOT EXISTS idx_user_images_hash ON USER_IMAGES (hash);
CREATE INDEX IF NOT EXISTS idx_user_images_createdAt ON USER_IMAGES (createdAt);
CREATE INDEX IF NOT EXISTS idx_user_images_updatedAt ON USER_IMAGES (updatedAt);

CREATE TRIGGER set_updatedAt
BEFORE UPDATE ON USER_IMAGES
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();
---- create above / drop below ----

DROP TRIGGER IF EXISTS set_updatedAt ON USER_IMAGES;

DROP INDEX IF EXISTS idx_user_images_exerciseId;
DROP INDEX IF EXISTS idx_user_images_hash;
DROP INDEX IF EXISTS idx_user_images_createdAt;
DROP INDEX IF EXISTS idx_user_images_updatedAt;

DROP TABLE IF EXISTS USER_IMAGES;

