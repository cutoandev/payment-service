-- +migrate Up
ALTER TABLE "estimation_history"
  RENAME COLUMN vehicle_payment_info TO payment_setting_data;

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
ALTER TABLE "estimation_history"
  RENAME COLUMN payment_setting_data TO vehicle_payment_info;
