-- +migrate Up
UPDATE transaction_history SET description = CASE description
  WHEN 'Chủ hàng xác nhận hóa đơn' THEN 'cash.shipper_confirm_receipt'
  WHEN 'Chuyển tiền phạt từ ví khả dụng của chủ hàng vào ví khá dụng của EXGO' THEN 'available_balance.shipper_add_fine_fee_to_exgo_description'
  WHEN 'Chuyển tiền phạt từ ví khả dụng của chủ hàng vào ví khả dụng của EXGO' THEN 'available_balance.shipper_add_fine_fee_to_exgo_description'
  WHEN 'Chuyển tiền phạt từ ví khả dụng của chủ xe vào ví khả dụng của EXGO' THEN 'available_balance.truck_operator_add_fine_fee_to_exgo_description'
  WHEN 'Exgo chuyển tiền phạt vào tài khoản khả dụng của tài xế' THEN 'available_balance.exgo_add_fine_fee_to_driver_description'
  WHEN 'Hệ thống trừ tiền phạt vào tài khoản khả dụng của chủ hàng' THEN 'available_balance.sys_subtract_fine_fee_from_shipper_description'
  WHEN 'Hệ thống trừ tiền phạt vào tài khoản khả dụng của chủ xe' THEN 'available_balance.sys_subtract_fine_fee_from_truck_operator_description'
  WHEN 'Hệ thống trừ tiền phạt vào tài khoản khả dụng của EXGO' THEN 'available_balance.sys_subtract_fine_fee_from_exgo_description'
  WHEN 'Tài xế hoàn thành đơn hàng' THEN 'cash.driver_complete_order'
END
WHERE length(description) > 0;

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back
UPDATE transaction_history SET description = CASE description
  WHEN 'cash.shipper_confirm_receipt' THEN 'Chủ hàng xác nhận hóa đơn'
  WHEN 'available_balance.shipper_add_fine_fee_to_exgo_description' THEN 'Chuyển tiền phạt từ ví khả dụng của chủ hàng vào ví khả dụng của EXGO'
  WHEN 'available_balance.truck_operator_add_fine_fee_to_exgo_description' THEN 'Chuyển tiền phạt từ ví khả dụng của chủ xe vào ví khả dụng của EXGO'
  WHEN 'available_balance.exgo_add_fine_fee_to_driver_description' THEN 'Exgo chuyển tiền phạt vào tài khoản khả dụng của tài xế'
  WHEN 'available_balance.sys_subtract_fine_fee_from_shipper_description' THEN 'Hệ thống trừ tiền phạt vào tài khoản khả dụng của chủ hàng'
  WHEN 'available_balance.sys_subtract_fine_fee_from_truck_operator_description' THEN 'Hệ thống trừ tiền phạt vào tài khoản khả dụng của chủ xe'
  WHEN 'available_balance.sys_subtract_fine_fee_from_exgo_description' THEN 'Hệ thống trừ tiền phạt vào tài khoản khả dụng của EXGO'
  WHEN 'cash.driver_complete_order' THEN 'Tài xế hoàn thành đơn hàng'
END
WHERE length(description) > 0;
