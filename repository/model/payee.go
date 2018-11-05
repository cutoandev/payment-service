package model

type (
	// InternalPayee use to marshal JSON to store in DB
	InternalPayee struct {
		Info InternalPayeeInfo `json:"payee" structs:"payee"`
	}

	InternalPayeeInfo struct {
		UserID   string `json:"user_id" structs:"user_id"`
		UserName string `json:"user_name" structs:"user_name"`
		Role     string `json:"role" structs:"role"`
	}
)
