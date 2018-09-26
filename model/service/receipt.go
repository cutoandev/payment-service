package service

type (
	// Boot is model JSON from user-service
	Receipt struct {
		Status  int    `json:"status,omitempty"`
		Message string `json:"message,omitempty"`
		Data    struct {
			ID    string  `json:"id"`
			Total float64 `json:"total"`
		} `json:"data,omitempty"`
	}
)
