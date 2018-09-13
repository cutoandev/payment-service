package model

type (
	Receipt struct {
		ID        string  `db:"id"`
		OrderID   string  `db:"order_id"`
		ShipperID string  `db:"shipper_id"`
		Status    int     `db:"status"`
		BaseFare  float64 `db:"base_fare"`

		Distance          float64 `db:"distance"`
		DistanceUnitPrice float64 `db:"distance_unit_price"`
		DistanceFee       float64 `db:"distance_fee"`

		RouteFee float64 `db:"route_fee"`
		StopFee  float64 `db:"stop_fee"`
		Surge    float64 `db:"surge"`

		WaitingMinutes   *float64 `db:"waiting_minutes"`
		WaitingUnitPrice float64  `db:"waiting_unit_price"`
		WaitingFee       *float64 `db:"waiting_fee"`

		TruckOwerFee float64 `db:"truck_ower_fee"`
		BookingFee   float64 `db:"booking_fee"`
		Promotion    float64 `db:"promotion"`
		SubTotal     float64 `db:"sub_total"`
		VAT          float64 `db:"vat"`
		Tips         string  `db:"tips"`
		Total        float64 `db:"total"`
		BaseModel
	}
)
