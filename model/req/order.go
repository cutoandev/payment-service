package req

type (
	ConfirmReceipt struct {
		OrderID   string `json:"order_id" valid:"required,emoji,length(20|30)"`
		ShipperID string `json:"shipper_id" valid:"required,emoji,length(20|30)"`
		ReceiptID string `json:"receipt_id" valid:"required,emoji,length(20|30)"`
	}

	CompleteOrder struct {
		OrderID   string  `json:"order_id" valid:"required,emoji,length(20|30)"`
		ShipperID string  `json:"shipper_id" valid:"required,emoji,length(20|30)"`
		DriverID  string  `json:"driver_id" valid:"required,emoji,length(20|30)"`
		Receipt   Receipt `json:"receipt" valid:"required"`
	}

	Receipt struct {
		ReceiptID  string  `json:"receipt_id" valid:"required,emoji,length(20|30)"`
		BookingFee float64 `json:"booking_fee" valid:"required"`
		Total      float64 `json:"total" valid:"required"`
	}
)
