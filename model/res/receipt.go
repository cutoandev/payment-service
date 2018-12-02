package res

type (
	BaseReceipt struct {
		ReceiptID     string        `json:"receipt_id,omitempty" structs:"receipt_id,omitempty"`
		FareBreakdown FareBreakdown `json:"fare_breakdown,omitempty" structs:"fare_breakdown,omitempty"`
		Surge         float64       `json:"surge,omitempty" structs:"surge,omitempty"`
		VAT           float64       `json:"vat,omitempty" structs:"vat,omitempty"`
		TipList       []Tip         `json:"tip_list,omitempty" structs:"tip_list,omitempty"`
		TipFeeTotal   float64       `json:"tip_fee_total,omitempty" structs:"tip_fee_total,omitempty"`
		Total         float64       `json:"total" structs:"total"`
		Version       string        `json:"version" structs:"version"`

		// Only estimate for driver
		YouReceive    float64       `json:"you_receive,omitempty" structs:"you_receive,omitempty"`
		TruckOperator TruckOperator `json:"truck_operator,omitempty" structs:"truck_operator,omitempty"`
		Exgo          Exgo          `json:"exgo,omitempty" structs:"exgo,omitempty"`
	}

	FareBreakdown struct {
		BaseFare float64     `json:"base_fare,omitempty" structs:"base_fare,omitempty"`
		Distance DistanceFee `json:"distance,omitempty" structs:"distance,omitempty"`
		RouteFee float64     `json:"route_fee,omitempty" structs:"route_fee,omitempty"`
		StopFee  float64     `json:"stop_fee,omitempty" structs:"stop_fee,omitempty"`
		Waiting  WaitingFee  `json:"waiting,omitempty" structs:"waiting,omitempty"`
	}

	TruckOperator struct {
		Profit  float64 `json:"profit,omitempty" structs:"profit,omitempty"`
		Fee     float64 `json:"fee,omitempty" structs:"fee,omitempty"`
		Receive float64 `json:"receive,omitempty" structs:"receive,omitempty"`
	}

	Exgo struct {
		BookingFee float64 `json:"booking_fee,omitempty" structs:"booking_fee,omitempty"`
		Receive    float64 `json:"receive,omitempty" structs:"receive,omitempty"`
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

	// Tip is shipper tips
	Tip struct {
		TimeStr string  `json:"time,omitempty" structs:"time,omitempty"`
		Fee     float64 `json:"fee,omitempty" structs:"fee,omitempty"`
	}
)

type (
	ExtraReceipt struct {
		WaitingFees ExtraWaitingList `json:"waiting_fee_list,omitempty" structs:"waiting_fee_list,omitempty"`
		OtherFees   ExtraOtherList   `json:"other_fee_list,omitempty" structs:"other_fee_list,omitempty"`
		Tips        ExtraTipList     `json:"tip_list,omitempty" structs:"tip_list,omitempty"`
		VAT         float64          `json:"vat,omitempty,omitempty" structs:"vat,omitempty"`
		Total       float64          `json:"total,omitempty" structs:"total,omitempty"`
		Version     string           `json:"version" structs:"version"`
	}

	// Waiting list
	ExtraWaitingList struct {
		List              []ExtraWaitingFee `json:"list,omitempty" structs:"list,omitempty"`
		MaxWaitingMinutes float64           `json:"max_waiting_minutes,omitempty" structs:"max_waiting_minutes,omitempty"`
		UnitPrice         float64           `json:"unit_price,omitempty" structs:"unit_price,omitempty"`
		Total             float64           `json:"total,omitempty" structs:"total,omitempty"`
	}
	ExtraWaitingFee struct {
		ScheduleID string  `json:"schedule_id" structs:"schedule_id"`
		StatusText string  `json:"status" structs:"status"`
		Minutes    float64 `json:"minutes" structs:"minutes"`
		Fee        float64 `json:"fee" structs:"fee"`
	}

	// Other fee list
	ExtraOtherList struct {
		List  []ExtraOtherFee `json:"list,omitempty" structs:"list,omitempty"`
		Total float64         `json:"total,omitempty" structs:"total,omitempty"`
	}
	ExtraOtherFee struct {
		Type     string   `json:"type" structs:"type"`
		Name     string   `json:"name" structs:"name"`
		Fee      float64  `json:"fee" structs:"fee"`
		Note     string   `json:"note" structs:"note"`
		FilesURL []string `json:"files_url" structs:"files_url"`
		TimeStr  string   `json:"time" structs:"time"`
	}

	// Tip list
	ExtraTipList struct {
		List  []Tip   `json:"list,omitempty" structs:"list,omitempty"`
		Total float64 `json:"total,omitempty" structs:"total,omitempty"`
	}
)
