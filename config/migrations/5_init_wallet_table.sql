-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE wallet
(
    id TEXT PRIMARY KEY NOT NULL,
    user_id TEXT NOT NULL UNIQUE,
    user_role TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 0,
    available_balance numeric(17,2) DEFAULT 0 NOT NULL,
    ledger_balance numeric(17,2) DEFAULT 0 NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);
CREATE UNIQUE INDEX wallet_id_uindex ON "wallet"(
  "id" ASC
);

CREATE TRIGGER set_updated_at_timestamp
BEFORE UPDATE ON wallet
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_timestamp();

INSERT INTO public.wallet (id, user_id, user_role, status) VALUES ('exgo', 'exgo', 'Admin', 'Active');
-- +migrate StatementEnd

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TRIGGER IF EXISTS set_updated_at_timestamp ON wallet;
DROP TABLE wallet;
