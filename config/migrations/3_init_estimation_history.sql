-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE estimation_history
(
    id TEXT NOT NULL PRIMARY KEY,
    order_id TEXT NOT NULL,
    shipper_id TEXT NOT NULL,
    order_info JSON NOT NULL,
    vehicle_payment_info JSON NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);
CREATE UNIQUE INDEX estimation_history_id_uindex ON "estimation_history"(
  "id" ASC
);

-- +migrate StatementEnd


-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE "estimation_history";
