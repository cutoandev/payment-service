package service

type (
	// Boot is model JSON from user-service
	Receipt struct {
		Status  int    `json:"status,omitempty"`
		Message string `json:"message,omitempty"`
		Data    struct {
			ID          string  `json:"id"`
			BaseFare    float64 `json:"base_fare"`
			DistanceFee float64 `json:"distance_fee"`
			RouteFee    float64 `json:"route_fee"`
			StopFee     float64 `json:"stop_fee"`
			Surge       float64 `json:"surge"`
			TipFeeTotal float64 `json:"tip_fee_total"`
			WaitingFee  float64 `json:"waiting_fee"`
			Total       float64 `json:"total"`
		} `json:"data,omitempty"`
	}
)
