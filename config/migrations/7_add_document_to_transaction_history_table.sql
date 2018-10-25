-- +migrate Up
ALTER TABLE "transaction_history"
  ADD COLUMN documents JSONB DEFAULT '{"documents":[]}';

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
ALTER TABLE "transaction_history"
  DROP COLUMN documents;
