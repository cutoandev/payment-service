-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE vehicle_payment_info
(
    id text PRIMARY KEY NOT NULL,
    velocity numeric(5,2) DEFAULT 0.75 NOT NULL,
    unit_price numeric(17,2) DEFAULT 0 NOT NULL,
    base_fare numeric(17,2) DEFAULT 0 NOT NULL,
    stop_fee numeric(17,2) DEFAULT 0 NOT NULL,
    waiting_fee numeric(17,2) DEFAULT 0 NOT NULL,
    overnight_fee numeric(17,2) DEFAULT 0 NOT NULL,
    cancel_before_moving_time numeric(17,2) DEFAULT 0 NOT NULL,
    cancel_pick_up_place numeric(17,2) DEFAULT 0 NOT NULL,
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
COMMENT ON COLUMN vehicle_payment_info.overnight_fee IS 'Phí qua đêm';
COMMENT ON COLUMN vehicle_payment_info.cancel_before_moving_time IS 'Hủy trước thời gian bắt đầu đi';
COMMENT ON COLUMN vehicle_payment_info.cancel_pick_up_place IS 'Hủy đơn hàng lúc nhận hàng';
-- +migrate StatementEnd


-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
-- DROP INDEX vehicle_payment_info_id_uindex ON "vehicle_payment_info";
DROP TABLE "vehicle_payment_info";
