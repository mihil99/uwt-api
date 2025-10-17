CREATE TYPE set_type AS ENUM (
  'STRAIGHT',
  'DROP',
  'SUPER',
  'PYRAMID'
);

---- create above / drop below ----

DROP TYPE IF EXISTS set_type;
