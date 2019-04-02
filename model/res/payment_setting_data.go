package res

type (
	PaymentSettings struct {
		PaymentSettings []*PaymentSetting `json:"payment_settings" structs:"payment_settings"`
	}

	PaymentSetting struct {
		VehicleType              string  `json:"vehicle_type" structs:"vehicle_type"`
		UserRole                 string  `json:"user_role" structs:"user_role"`
		Velocity                 float64 `json:"velocity" structs:"velocity"`
		UnitPrice                float64 `json:"unit_price" structs:"unit_price"`
		UnitTimePrice            float64 `json:"unit_time_price" structs:"unit_time_price"`
		BaseFare                 float64 `json:"base_fare" structs:"base_fare"`
		StopFee                  float64 `json:"stop_fee" structs:"stop_fee"`
		WaitingFee               float64 `json:"waiting_fee" structs:"waiting_fee"`
		MaxWaitingMinutes        float64 `json:"max_waiting_minutes" structs:"max_waiting_minutes"`
		CancelWaitingForMatching float64 `json:"cancel_waiting_for_matching" structs:"cancel_waiting_for_matching"`
		CancelDriverAccepted     float64 `json:"cancel_driver_accepted" structs:"cancel_driver_accepted"`
		CancelUpcoming           float64 `json:"cancel_upcoming" structs:"cancel_upcoming"`
		CancelStartTrip          float64 `json:"cancel_start_trip" structs:"cancel_start_trip"`
		TruckOperatorFee         float64 `json:"truck_operator_fee" structs:"truck_operator_fee"`
		TruckOperatorProfit      float64 `json:"truck_operator_profit" structs:"truck_operator_profit"`
		BookingFee               float64 `json:"booking_fee" structs:"booking_fee"`
		VAT                      float64 `json:"vat" structs:"vat"`
		Version                  string  `json:"version" structs:"version"`
		UpdatedAtStr             string  `json:"updated_at" structs:"updated_at"`
	}
)
