package model

type (
	// VehiclePaymentInfo is table in DB
	VehiclePaymentInfo struct {
		ID                     string  `db:"id" structs:"id"`
		Velocity               float64 `db:"velocity" structs:"velocity"`
		UnitPrice              float64 `db:"unit_price" structs:"unit_price"`
		BaseFare               float64 `db:"base_fare" structs:"base_fare"`
		StopFee                float64 `db:"stop_fee" structs:"stop_fee"`
		WaitingFee             float64 `db:"waiting_fee" structs:"waiting_fee"`
		OvernightFee           float64 `db:"overnight_fee" structs:"overnight_fee"`
		CancelBeforeMovingTime float64 `db:"cancel_before_moving_time" structs:"cancel_before_moving_time"`
		CancelPickUpPlace      float64 `db:"cancel_pick_up_place" structs:"cancel_pick_up_place"`
		BaseModel              `structs:"base_model"`
	}
)
