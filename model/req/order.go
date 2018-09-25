package req

type (
	ConfirmOrder struct {
		OrderID   string `json:"order_id" valid:"required,emoji,length(20|30)"`
		ShipperID string `json:"shipper_id" valid:"required,emoji,length(20|30)"`
		Receipt   struct {
			ReceiptID string  `json:"receipt_id" valid:"required,emoji,length(20|30)"`
			Total     float64 `json:"total" valid:"required"`
		} `json:"receipt" valid:"required"`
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
