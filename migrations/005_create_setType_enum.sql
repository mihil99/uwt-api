DO $$ BEGIN
  CREATE TYPE set_type AS ENUM (
    'UNKNOWN',
    'STRAIGHT',
    'DROP',
    'SUPER',
    'PYRAMID'
  );
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

---- create above / drop below ----

DROP TYPE IF EXISTS set_type;
