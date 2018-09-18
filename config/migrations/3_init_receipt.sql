-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE receipt
(
    id TEXT NOT NULL PRIMARY KEY,
    order_id TEXT NOT NULL,
    shipper_id TEXT NOT NULL,
    status INT NOT NULL DEFAULT 0,

    base_fare NUMERIC(17,2) NOT NULL,
    distance DOUBLE PRECISION NOT NULL,
    distance_unit_price NUMERIC(17,2) NOT NULL,
    distance_fee NUMERIC(17,2) NOT NULL,
    route_fee NUMERIC(17,2) NOT NULL,
    stop_fee NUMERIC(17,2) NOT NULL DEFAULT 0,
    surge NUMERIC(17,2) NOT NULL DEFAULT 0,
    waiting_minutes DOUBLE PRECISION,
    waiting_unit_price NUMERIC(17,2) NOT NULL,
    waiting_fee NUMERIC(17,2),
    truck_ower_fee NUMERIC(17,2) NOT NULL,
    booking_fee NUMERIC(17,2) NOT NULL,
    promotion NUMERIC(17,2) NOT NULL DEFAULT 0,
    sub_total NUMERIC(17,2) NOT NULL,
    vat NUMERIC(17,2) NOT NULL,
    tips  JSON,
    total NUMERIC(17,2) NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);
CREATE UNIQUE INDEX receipt_id_uindex ON "receipt"(
  "id" ASC
);

-- +migrate StatementEnd


-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE "receipt";
