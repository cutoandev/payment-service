-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE transaction_history
(
    id TEXT PRIMARY KEY NOT NULL,
    wallet_id TEXT NOT NULL,
    shipper_id TEXT NULL,
    driver_id TEXT NULL,
    order_id TEXT NULL,
    receipt_id TEXT NULL,
    available_balance numeric(17,2) NOT NULL,
    ledger_balance numeric(17,2) DEFAULT 0 NOT NULL,
    change_value numeric(17,2) NOT NULL,
    transaction_type TEXT NOT NULL DEFAULT 0, -- use enum
    description TEXT NOT NULL,
    payer JSONB NOT NULL,
    payee JSONB NOT NULL,
    request_info JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT "fk_transaction_history_wallet_id"
      FOREIGN KEY ("wallet_id")
      REFERENCES "wallet" ("id")
      ON DELETE NO ACTION
      ON UPDATE NO ACTION
);

CREATE UNIQUE INDEX transaction_history_id_uindex ON "transaction_history"(
  "id" ASC
);

CREATE INDEX payer_idx_gin ON "transaction_history" USING GIN (payer);
CREATE INDEX payee_idx_gin ON "transaction_history" USING GIN (payee);
-- +migrate StatementEnd

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE "transaction_history";
