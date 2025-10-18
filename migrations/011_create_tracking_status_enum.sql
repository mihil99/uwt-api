DO $$ BEGIN
  CREATE TYPE tracking_status AS ENUM (
    'PLANNED',
    'CURRENT',
    'DONE',
    'CHANGED'
  );
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

---- create above / drop below ----

DROP TYPE IF EXISTS tracking_status;
