package model

type (
	// InternalPayee use to marshal JSON to store in DB
	InternalPayee struct {
		Info *InternalPayeeInfo `json:"payee" structs:"payee"`
	}

	InternalPayeeInfo struct {
		UserID   string `json:"user_id,omitempty" structs:"user_id,omitempty"`
		UserName string `json:"user_name,omitempty" structs:"user_name,omitempty"`
		Role     string `json:"role,omitempty" structs:"role,omitempty"`
	}
)
