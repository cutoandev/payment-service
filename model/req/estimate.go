package req

type (
	// EstimateInfo is request data
	EstimateInfo struct {
		VehicleID string     `json:"vehicle_id" valid:"required,emoji"`
		OrderID   string     `json:"order_id" valid:"required,emoji"`
		ShipperID string     `json:"shipper_id" valid:"required,emoji"`
		Distance  float64    `json:"distance" valid:"required,range(1|9000000000)"`
		Time      float64    `json:"time" valid:"required,range(1|9000000000)"`
		PlaceID   string     `json:"place_id" valid:"required,emoji"`
		Tips      []Tip      `json:"tips" valid:"required"`
		Schedules []Schedule `json:"schedules" valid:"required"`
	}

	// Tip is shipper tips
	Tip struct {
		Note  string `json:"note" valid:"required,emoji"`
		Money int    `json:"money"`
	}

	Schedule struct {
		Address     string  `json:"address" valid:"required,length(0|255),emoji"`
		PlaceID     string  `json:"place_id" valid:"required,length(0|255),emoji"`
		Longitude   float64 `json:"longitude" valid:"required,checkLongitude"`
		Latitude    float64 `json:"latitude" valid:"required,checkLatitude"`
		CheckInStr  string  `json:"check_in" valid:"required,rfc3339"`
		CheckOutStr string  `json:"check_out" valid:"rfc3339"`
		StatusStr   string  `json:"status" valid:"required,emoji"`
	}
)
