package service

type (
	// IDs is list of drivers or shippers id, uses for request user-service
	IDs struct {
		IDs  []string `json:"ids,omitempty" structs:"ids,omitempty"`
		Role string   `json:"role,omitempty" structs:"role,omitempty"`
	}

	Message struct {
		Status  int    `json:"status,omitempty"`
		Message string `json:"message,omitempty"`
	}
)
