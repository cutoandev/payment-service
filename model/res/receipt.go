package res

type (
	Receipt struct {
		ReceiptID     string        `json:"receipt_id" structs:"receipt_id"`
		FareBreakdown FareBreakdown `json:"fare_breakdown,omitempty" structs:"fare_breakdown,omitempty"`
		ServiceFee    ServiceFee    `json:"service_fee,omitempty" structs:"service_fee,omitempty"`
		SubTotal      float64       `json:"sub_total,omitempty" structs:"sub_total,omitempty"`
		VAT           float64       `json:"vat,omitempty" structs:"vat,omitempty"`
		Tips          []Tip         `json:"tips,omitempty" structs:"tips,omitempty"`
		Total         float64       `json:"total,omitempty" structs:"total"`
	}

	FareBreakdown struct {
		BaseFare float64     `json:"base_fare,omitempty" structs:"base_fare,omitempty"`
		Distance DistanceFee `json:"distance,omitempty" structs:"distance,omitempty"`
		RouteFee float64     `json:"route_fee,omitempty" structs:"route_fee,omitempty"`
		StopFee  float64     `json:"stop_fee,omitempty" structs:"stop_fee,omitempty"`
		Surge    float64     `json:"surge,omitempty" structs:"surge,omitempty"`
		Waiting  WaitingFee  `json:"waiting,omitempty" structs:"waiting,omitempty"`
	}

	DistanceFee struct {
		Distance  float64 `json:"distance,omitempty" structs:"distance,omitempty"`
		UnitPrice float64 `json:"unit_price,omitempty" structs:"unit_price,omitempty"`
		Fee       float64 `json:"fee,omitempty" structs:"fee,omitempty"`
	}

	WaitingFee struct {
		Minutes   float64 `json:"minutes,omitempty" structs:"minutes,omitempty"`
		UnitPrice float64 `json:"unit_price,omitempty" structs:"unit_price,omitempty"`
		Fee       float64 `json:"fee,omitempty" structs:"fee,omitempty"`
	}

	ServiceFee struct {
		TruckOwerFee float64 `json:"truck_ower_fee,omitempty" structs:"truck_ower_fee,omitempty"`
		BookingFee   float64 `json:"booking_fee,omitempty" structs:"booking_fee,omitempty"`
		Promotion    float64 `json:"promotion,omitempty" structs:"promotion,omitempty"`
	}

	// Tip is shipper tips
	Tip struct {
		Time string `json:"time,omitempty" structs:"time,omitempty"`
		Fee  int    `json:"fee,omitempty" structs:"fee,omitempty"`
	}
)
