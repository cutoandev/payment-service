package model

type (
	EstimationHistory struct {
		ID                 string `db:"id"`
		OrderID            string `db:"order_id"`
		ShipperID          string `db:"shipper_id"`
		OrderInfo          string `db:"order_info"`
		VehiclePaymentInfo string `db:"vehicle_payment_info"`
		BaseModel
	}
)
