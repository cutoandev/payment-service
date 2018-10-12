package req

type (
	// EstimateInfo is request data
	EstimateInfo struct {
		VehicleID string     `json:"vehicle_id" valid:"required,emoji"`
		OrderID   string     `json:"order_id" valid:"required,emoji"`
		ShipperID string     `json:"shipper_id" valid:"required,emoji"`
		Distance  float64    `json:"distance" valid:"required,range(1|9000000000)"`
		ETA       float64    `json:"eta" valid:"required,range(1|9000000000)"`
		Tips      []Tip      `json:"tips"`
		OtherFees []OtherFee `json:"other_fees"`
		Schedules []Schedule `json:"schedules"`
	}

	// Tip is shipper tips
	Tip struct {
		Time string  `json:"time" valid:"required,rfc3339"`
		Fee  float64 `json:"fee" valid:"required,range(10000|10000000)"`
	}

	OtherFee struct {
		Type     int      `json:"type" valid:"required"`
		Name     string   `json:"name" valid:"required"`
		Fee      float64  `json:"fee" valid:"required,range(10000|1000000)"`
		Note     string   `json:"note"`
		FilesURL []string `json:"files_url"`
		TimeStr  string   `json:"time" valid:"required"`
	}

	Schedule struct {
		ScheduleID     string  `json:"schedule_id" valid:"required,length(0|255),emoji"`
		Address        string  `json:"address" valid:"required,length(0|255),emoji"`
		PlaceID        string  `json:"place_id" valid:"required,length(0|255),emoji"`
		Longitude      float64 `json:"longitude" valid:"required,checkLongitude"`
		Latitude       float64 `json:"latitude" valid:"required,checkLatitude"`
		CheckInStr     string  `json:"check_in" valid:"required,rfc3339"`
		CheckOutStr    string  `json:"check_out" valid:"rfc3339"`
		WaitingMinutes float64 `json:"waiting_minutes" valid:"required"`
		StatusStr      string  `json:"status" valid:"required,emoji"`
	}
)
