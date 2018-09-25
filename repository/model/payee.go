package model

type (
	// InternalPayee use to marshal JSON to store in DB
	InternalPayee struct {
		Info InternalPayeeInfo `json:"payee" structs:"payee"`
	}

	InternalPayeeInfo struct {
		UserID string `json:"user_id" structs:"user_id"`
		Role   int    `json:"role" structs:"role"`
	}
)
