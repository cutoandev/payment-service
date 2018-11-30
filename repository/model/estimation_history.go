package model

type (
	EstimationHistory struct {
		ID                 string `db:"id"`
		OrderID            string `db:"order_id"`
		ShipperID          string `db:"shipper_id"`
		OrderInfo          string `db:"order_info"`
		PaymentSettingData string `db:"payment_setting_data"`
		BaseModel
	}
)
