package req

type (
	ConfirmReceipt struct {
		OrderID   string `json:"order_id" valid:"required,emoji,length(20|30)"`
		ShipperID string `json:"shipper_id" valid:"required,emoji,length(20|30)"`
		ReceiptID string `json:"receipt_id" valid:"required,emoji,length(20|30)"`
	}

	CompleteOrder struct {
		OrderID          string `json:"order_id" valid:"required,emoji,length(20|30)"`
		ShipperID        string `json:"shipper_id" valid:"required,emoji,length(20|30)"`
		DriverID         string `json:"driver_id" valid:"required,emoji,length(20|30)"`
		DriverReceiptID  string `json:"driver_receipt_id" valid:"required,emoji,length(20|30)"`
		ShipperReceiptID string `json:"shipper_receipt_id" valid:"required,emoji,length(20|30)"`
	}

	CancelOrder struct {
		OrderID          string `json:"order_id" valid:"required,emoji,length(20|30)"`
		ShipperID        string `json:"shipper_id" valid:"required,emoji,length(20|30)"`
		DriverID         string `json:"driver_id" valid:"emoji,length(20|30)"`
		ShipperReceiptID string `json:"shipper_receipt_id" valid:"required,emoji,length(20|30)"`
		DriverReceiptID  string `json:"driver_receipt_id" valid:"required,emoji,length(20|30)"`
	}
)
