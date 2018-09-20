-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE transaction
(
    id text PRIMARY KEY NOT NULL,
    wallet_id TEXT NOT NULL,
    available_balance numeric(17,2) NOT NULL,
    ledger_balance numeric(17,2) DEFAULT 0 NOT NULL,
    change_value numeric(17,2) NOT NULL,
    exchange_type INT NOT NULL DEFAULT 0, -- use enum
    description TEXT NOT NULL,
    payer JSON NOT NULL,
    payee jSON NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT "fk_transaction_wallet_id"
      FOREIGN KEY ("wallet_id")
      REFERENCES "wallet" ("id")
      ON DELETE NO ACTION
      ON UPDATE NO ACTION
);
CREATE UNIQUE INDEX transaction_id_uindex ON "wallet"(
  "id" ASC
);
-- +migrate StatementEnd

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE transaction;
