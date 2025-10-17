CREATE TYPE tracking_status AS ENUM (
  'PLANNED',
  'CURRENT',
  'DONE',
  'CHANGED'
);

---- create above / drop below ----

DROP TYPE IF EXISTS tracking_status;
