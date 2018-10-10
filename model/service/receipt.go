package service

type (
	// Boot is model JSON from user-service
	Receipt struct {
		Status  int    `json:"status,omitempty"`
		Message string `json:"message,omitempty"`
		Data    struct {
			ID                string                   `json:"id"`
			BaseFare          float64                  `json:"base_fare"`
			DistanceFee       float64                  `json:"distance_fee"`
			RouteFee          float64                  `json:"route_fee"`
			StopFee           float64                  `json:"stop_fee"`
			Surge             float64                  `json:"surge"`
			TipFeeTotal       float64                  `json:"tip_fee_total"`
			Total             float64                  `json:"total"`
			ExTipFeeTotal     []TipReceipt             `json:"ex_tip_fee_total"`
			ExWaitingFeeTotal []WaitingFeeExtraReceipt `json:"ex_waiting_fee_total"`
			ExOtherFeeTotal   float64                  `json:"ex_other_fee_total"`
		} `json:"data,omitempty"`
	}

	TipReceipt struct {
		Fee     float64 `db:"fee" json:"fee" structs:"fee"`
		TimeStr string  `db:"time" json:"time" structs:"time"`
	}

	WaitingFeeExtraReceipt struct {
		ScheduleID string  `json:"schedule_id" structs:"schedule_id"`
		StatusStr  string  `json:"status" structs:"status"`
		Minutes    float64 `json:"minutes" structs:"minutes"`
		Fee        float64 `json:"fee" structs:"fee"`
	}
)
