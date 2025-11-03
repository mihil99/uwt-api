DO $$ BEGIN
  CREATE TYPE auth_type AS ENUM (
    'GOOGLE',
    'FACEBOOK',
    'BASIC'
  );
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

---- create above / drop below ----

DROP TYPE IF EXISTS auth_type;
