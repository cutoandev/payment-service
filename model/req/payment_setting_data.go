package req

type (
	PaymentSetting struct {
		VehicleType              string  `json:"vehicle_type" valid:"required"`
		UserRole                 string  `json:"user_role" valid:"required"`
		Velocity                 float64 `json:"velocity" valid:"required"`
		UnitPrice                float64 `json:"unit_price" valid:"required"`
		UnitTimePrice            float64 `json:"unit_time_price" valid:"required"`
		BaseFare                 float64 `json:"base_fare" valid:"required"`
		StopFee                  float64 `json:"stop_fee" valid:"required"`
		WaitingFee               float64 `json:"waiting_fee" valid:"required"`
		MaxWaitingMinutes        float64 `json:"max_waiting_minutes" valid:"required"`
		CancelWaitingForMatching float64 `json:"cancel_waiting_for_matching" valid:"required"`
		CancelDriverAccepted     float64 `json:"cancel_driver_accepted" valid:"required"`
		CancelUpcoming           float64 `json:"cancel_upcoming" valid:"required"`
		CancelStartTrip          float64 `json:"cancel_start_trip" valid:"required"`
		TruckOperatorFee         float64 `json:"truck_operator_fee" valid:"required"`
		TruckOperatorProfit      float64 `json:"truck_operator_profit" valid:"required"`
		BookingFee               float64 `json:"booking_fee" valid:"required"`
		VAT                      float64 `json:"vat" valid:"required"`
		Version                  string  `json:"version" structs:"version"`
	}
)
