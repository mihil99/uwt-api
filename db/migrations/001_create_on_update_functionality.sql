CREATE OR REPLACE FUNCTION trigger_set_onUpdated()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updatedAt = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

---- create above / drop below ----

DROP FUNCTION IF EXISTS tigger_set_onUpdated();
