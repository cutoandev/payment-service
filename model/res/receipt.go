package res

type (
	Receipt struct {
		ServiceFee    ServiceFee    `json:"service_fee" structs:"service_fee"`
		FareBreakdown FareBreakdown `json:"fare_breakdown" structs:"fare_breakdown"`
		Total         float64       `json:"total" structs:"total"`
	}

	FareBreakdown struct {
		BaseFare    float64 `json:"base_fare" structs:"base_fare"`
		DistanceFee float64 `json:"distance_fee" structs:"distance_fee"`
		RouteFee    float64 `json:"route_fee" structs:"route_fee"`
		StopFee     float64 `json:"stop_fee" structs:"stop_fee"`
		Surge       float64 `json:"surge" structs:"surge"`
	}

	ServiceFee struct {
		TruckOwerFee float64 `json:"truck_ower_fee" structs:"truck_ower_fee"`
		BookingFee   float64 `json:"booking_fee" structs:"booking_fee"`
		Promotion    float64 `json:"promotion" structs:"promotion"`
	}
)
