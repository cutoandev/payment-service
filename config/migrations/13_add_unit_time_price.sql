-- +migrate Up
ALTER TABLE "payment_setting_data"
  ADD COLUMN unit_time_price NUMERIC(17,2) DEFAULT 0;

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
ALTER TABLE "payment_setting_data"
  DROP COLUMN unit_time_price;
