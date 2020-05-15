-- +migrate Up
-- +migrate StatementBegin
INSERT INTO "payment_setting_data"
("vehicle_type", "user_role", "velocity", "unit_price", "unit_time_price", "base_fare", "stop_fee", "waiting_fee",
 "max_waiting_minutes",
 "cancel_waiting_for_matching", "cancel_driver_accepted", "cancel_upcoming", "cancel_start_trip",
 "truck_operator_fee", "truck_operator_profit", "booking_fee", "vat", "version")
VALUES
-- Driver
('1.5T', 'Driver', 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0.0, 0.0, 0.0, 0.0, 'V_DEMO');
-- Đơn giá ở đây đã được làm tròn
-- +migrate StatementEnd
