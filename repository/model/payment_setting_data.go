package model

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	timeUtil "bitbucket.org/exgo-microservices/exgo-common/time"
	"time"
)

type (
	// PaymentSettingData is table in DB
	PaymentSettingData struct {
		ID                       int     `db:"id" structs:"id"`
		VehicleType              string  `db:"vehicle_type" structs:"vehicle_type"`
		UserRole                 string  `db:"user_role" structs:"user_role"`
		Velocity                 float64 `db:"velocity" structs:"velocity"`
		UnitPrice                float64 `db:"unit_price" structs:"unit_price"`
		UnitTimePrice            float64 `db:"unit_time_price" structs:"unit_time_price"`
		BaseFare                 float64 `db:"base_fare" structs:"base_fare"`
		StopFee                  float64 `db:"stop_fee" structs:"stop_fee"`
		WaitingFee               float64 `db:"waiting_fee" structs:"waiting_fee"`
		MaxWaitingMinutes        float64 `db:"max_waiting_minutes" structs:"max_waiting_minutes"`
		CancelWaitingForMatching float64 `db:"cancel_waiting_for_matching" structs:"cancel_waiting_for_matching"`
		CancelDriverAccepted     float64 `db:"cancel_driver_accepted" structs:"cancel_driver_accepted"`
		CancelUpcoming           float64 `db:"cancel_upcoming" structs:"cancel_upcoming"`
		CancelStartTrip          float64 `db:"cancel_start_trip" structs:"cancel_start_trip"`
		TruckOperatorFee         float64 `db:"truck_operator_fee" structs:"truck_operator_fee"`
		TruckOperatorProfit      float64 `db:"truck_operator_profit" structs:"truck_operator_profit"`
		BookingFee               float64 `db:"booking_fee" structs:"booking_fee"`
		VAT                      float64 `db:"vat" structs:"vat"`
		Version                  string  `db:"version" structs:"version"`
		BaseModel                `structs:"base_model"`
	}
)

// -------- copier --------
// UpdatedAtStr parse UpdatedAt to string
func (pm *PaymentSettingData) UpdatedAtStr() string {
	if pm.BaseModel.UpdatedAt != nil {
		timePared, _ := timeUtil.ParseTimeLoc(pm.BaseModel.UpdatedAt)
		return timePared.Format(time.RFC3339)
	}
	return ""
}
