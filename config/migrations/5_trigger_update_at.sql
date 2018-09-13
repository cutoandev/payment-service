-- +migrate Up
-- +migrate StatementBegin
CREATE OR REPLACE FUNCTION trigger_set_timestamp()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at_timestamp
BEFORE UPDATE ON vehicle_payment_info
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_timestamp();

CREATE TRIGGER set_updated_at_timestamp
BEFORE UPDATE ON receipt
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_timestamp();

CREATE TRIGGER set_updated_at_timestamp
BEFORE UPDATE ON estimation_history
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_timestamp();
-- +migrate StatementEnd

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TRIGGER IF EXISTS set_updated_at_timestamp ON vehicle_payment_info;
DROP TRIGGER IF EXISTS set_updated_at_timestamp ON receipt;
DROP TRIGGER IF EXISTS set_updated_at_timestamp ON estimation_history;
