-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE vehicle_payment_info
(
    id  SERIAL PRIMARY KEY,
    vehicle_type TEXT NOT NULL,
    user_role INT NOT NULL,
    velocity DOUBLE PRECISION DEFAULT 0.75 NOT NULL,
    unit_price NUMERIC(17,2) DEFAULT 0 NOT NULL,
    base_fare NUMERIC(17,2) DEFAULT 0 NOT NULL,
    stop_fee NUMERIC(17,2) DEFAULT 0 NOT NULL,
    waiting_fee NUMERIC(17,2) DEFAULT 0 NOT NULL,

    cancel_waiting_for_matching NUMERIC(17,2) DEFAULT 0 NOT NULL,
    cancel_driver_accepted NUMERIC(17,2) DEFAULT 0 NOT NULL,
    cancel_upcoming NUMERIC(17,2) DEFAULT 0 NOT NULL,
    cancel_start_trip NUMERIC(17,2) DEFAULT 0 NOT NULL,

    version TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);
CREATE UNIQUE INDEX vehicle_payment_info_id_uindex ON "vehicle_payment_info"(
  "id" ASC
);

COMMENT ON COLUMN vehicle_payment_info.velocity IS 'Vận tốc';
COMMENT ON COLUMN vehicle_payment_info.unit_price IS 'Đơn giá';
COMMENT ON COLUMN vehicle_payment_info.base_fare IS 'Cước cơ bản';
COMMENT ON COLUMN vehicle_payment_info.stop_fee IS 'Phí mỗi điểm dừng giao nhận phát sinh thêm';
COMMENT ON COLUMN vehicle_payment_info.waiting_fee IS 'Phí chờ đợi';
-- +migrate StatementEnd


-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
-- DROP INDEX vehicle_payment_info_id_uindex ON "vehicle_payment_info";
DROP TABLE "vehicle_payment_info";
