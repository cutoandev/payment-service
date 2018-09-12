package model

type (
	// VehiclePaymentInfo is table in DB
	VehiclePaymentInfo struct {
		ID                     string  `db:"id"`
		Velocity               float64 `db:"velocity"`
		UnitPrice              float64 `db:"unit_price"`
		BaseFare               float64 `db:"base_fare"`
		StopFee                float64 `db:"stop_fee"`
		WaitingFee             float64 `db:"waiting_fee"`
		OvernightFee           float64 `db:"overnight_fee"`
		CancelBeforeMovingTime float64 `db:"cancel_before_moving_time"`
		CancelPickUpPlace      float64 `db:"cancel_pick_up_place"`
		BaseModel
	}
)
