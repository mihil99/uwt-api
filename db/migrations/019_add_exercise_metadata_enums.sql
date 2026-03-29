DO $$ BEGIN
  CREATE TYPE body_part AS ENUM (
    'UNKNOWN',
    'CHEST',
    'BACK',
    'LEGS',
    'SHOULDERS',
    'ARMS',
    'CORE',
    'FULL_BODY'
  );
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
  CREATE TYPE exercise_type AS ENUM (
    'UNKNOWN',
    'STRENGTH',
    'CARDIO',
    'MOBILITY',
    'PLYOMETRIC'
  );
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
  CREATE TYPE equipment AS ENUM (
    'UNKNOWN',
    'BARBELL',
    'DUMBBELL',
    'KETTLEBELL',
    'MACHINE',
    'CABLE',
    'BODYWEIGHT',
    'RESISTANCE_BAND',
    'OTHER'
  );
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS body_part body_part NOT NULL DEFAULT 'UNKNOWN',
ADD COLUMN IF NOT EXISTS exercise_type exercise_type NOT NULL DEFAULT 'UNKNOWN',
ADD COLUMN IF NOT EXISTS equipment equipment NOT NULL DEFAULT 'UNKNOWN';

---- create above / drop below ----

ALTER TABLE exercises
DROP COLUMN IF EXISTS equipment,
DROP COLUMN IF EXISTS exercise_type,
DROP COLUMN IF EXISTS body_part;

DROP TYPE IF EXISTS equipment;
DROP TYPE IF EXISTS exercise_type;
DROP TYPE IF EXISTS body_part;
