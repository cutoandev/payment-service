package req

// NOTE: using 'structs' tag at here for parsing then store in estimate history table
type (
	// EstimateInfo is request data
	EstimateInfo struct {
		VehicleID string     `json:"vehicle_id" structs:"vehicle_id" valid:"required,emoji"`
		OrderID   string     `json:"order_id" structs:"order_id" valid:"required,emoji"`
		ShipperID string     `json:"shipper_id" structs:"shipper_id" valid:"required,emoji"`
		Distance  float64    `json:"distance" structs:"distance" valid:"required,range(1|9000000000)"`
		ETA       float64    `json:"eta" structs:"eta" valid:"required,range(1|9000000000)"`
		Tips      []Tip      `json:"tips" structs:"tips"`
		OtherFees []OtherFee `json:"other_fees" structs:"other_fees"`
		Schedules []Schedule `json:"schedules" structs:"schedules"`
	}

	// Tip is shipper tips
	Tip struct {
		Time string  `json:"time" structs:"time" valid:"required,rfc3339"`
		Fee  float64 `json:"fee" structs:"fee" valid:"required,range(10000|10000000)"`
	}

	OtherFee struct {
		Type     string   `json:"type" structs:"type" valid:"required"`
		Name     string   `json:"name" structs:"name" valid:"required"`
		Fee      float64  `json:"fee" structs:"fee" valid:"required,range(10000|1000000)"`
		Note     string   `json:"note" structs:"note"`
		FilesURL []string `json:"files_url" structs:"files_url"`
		TimeStr  string   `json:"time" structs:"time" valid:"required"`
	}

	Schedule struct {
		ScheduleID     string  `json:"schedule_id" structs:"schedule_id" valid:"required,length(0|255),emoji"`
		Address        string  `json:"address" structs:"address" valid:"required,length(0|255),emoji"`
		PlaceID        string  `json:"place_id" structs:"place_id" valid:"required,length(0|255),emoji"`
		Longitude      float64 `json:"longitude" structs:"longitude" valid:"required,checkLongitude"`
		Latitude       float64 `json:"latitude" structs:"latitude" valid:"required,checkLatitude"`
		CheckInStr     string  `json:"check_in" structs:"check_in" valid:"required,rfc3339"`
		CheckOutStr    string  `json:"check_out" structs:"check_out" valid:"rfc3339"`
		WaitingMinutes float64 `json:"waiting_minutes" structs:"waiting_minutes" valid:"required"`
		Status         string  `json:"status" structs:"status" valid:"required,emoji"`
	}
)
