-- +migrate Up
-- +migrate StatementBegin
INSERT INTO "payment_setting_data"
("vehicle_type", "user_role", "velocity", "unit_price", "unit_time_price", "base_fare", "stop_fee", "waiting_fee", "max_waiting_minutes",
"cancel_waiting_for_matching", "cancel_driver_accepted", "cancel_upcoming", "cancel_start_trip",
"truck_operator_fee", "truck_operator_profit", "booking_fee", "vat", "version")
VALUES
-- Driver
('0.5T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('1T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('2T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('2.5T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('3.5T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('5T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('8T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('10T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('11T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('12T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('15T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('18T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('30T',      'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO'),
('Container', 'Driver', 0.0,  0,  0,   0, 0,  0,   0,   0,   0,  0,  0, 0.0, 0.0,  0.0,  0.0,  'V_DEMO');
-- Đơn giá ở đây đã được làm tròn
-- +migrate StatementEnd

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
DELETE FROM payment_setting_data
WHERE version = 'V_DEMO';
