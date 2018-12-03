-- +migrate Up
-- +migrate StatementBegin
DROP TABLE IF EXISTS vehicle_payment_info;

CREATE TABLE payment_setting_data
(
    id  SERIAL PRIMARY KEY,
    vehicle_type TEXT NOT NULL,
    user_role TEXT NOT NULL,
    velocity DOUBLE PRECISION DEFAULT 0.75,
    unit_price NUMERIC(17,2) DEFAULT 0,
    base_fare NUMERIC(17,2) DEFAULT 0,
    stop_fee NUMERIC(17,2) DEFAULT 0,
    max_waiting_minutes INT DEFAULT 0,
    waiting_fee NUMERIC(17,2) DEFAULT 0,

    cancel_waiting_for_matching NUMERIC(17,2) DEFAULT 0,
    cancel_driver_accepted NUMERIC(17,2) DEFAULT 0,
    cancel_upcoming NUMERIC(17,2) DEFAULT 0,
    cancel_start_trip NUMERIC(17,2) DEFAULT 0,

    truck_operator_fee DOUBLE PRECISION DEFAULT 0.1,
    truck_operator_profit DOUBLE PRECISION DEFAULT 0.1,
    booking_fee DOUBLE PRECISION DEFAULT 0.2,
    vat DOUBLE PRECISION DEFAULT 0.1,

    version TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);
CREATE UNIQUE INDEX payment_setting_data_id_uindex ON "payment_setting_data"(
  "id" ASC
);

COMMENT ON COLUMN payment_setting_data.velocity IS 'Vận tốc';
COMMENT ON COLUMN payment_setting_data.unit_price IS 'Đơn giá';
COMMENT ON COLUMN payment_setting_data.base_fare IS 'Cước cơ bản';
COMMENT ON COLUMN payment_setting_data.stop_fee IS 'Phí mỗi điểm dừng giao nhận phát sinh thêm';
COMMENT ON COLUMN payment_setting_data.max_waiting_minutes IS 'Số phút tối đa chờ';
COMMENT ON COLUMN payment_setting_data.waiting_fee IS 'Phí chờ đợi';
-- +migrate StatementEnd


-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE "payment_setting_data";
