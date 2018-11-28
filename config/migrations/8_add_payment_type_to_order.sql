-- +migrate Up
ALTER TABLE "transaction_history"
  ADD COLUMN payment_type TEXT NULL;

UPDATE "transaction_history"
  SET
    payment_type = 'Topup'
  WHERE payment_type = '';

ALTER TABLE transaction_history ALTER COLUMN wallet_id DROP NOT NULL;

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
ALTER TABLE "transaction_history"
  DROP COLUMN payment_type;
