package model

type (

	// InternalPayer use to marshal JSON to store in DB
	InternalPayer struct {
		Info *InternalPayerInfo `json:"payer" structs:"payer"`
	}
	InternalPayerInfo struct {
		UserID   string `json:"user_id,omitempty" structs:"user_id,omitempty"`
		UserName string `json:"user_name,omitempty" structs:"user_name,omitempty"`
		Role     string `json:"role,omitempty" structs:"role,omitempty"`
	}

	// ExternalPayer use to marshal JSON to store in DB
	ExternalPayer struct {
		Info ExternalPayerInfo `json:"payer" structs:"payer"`
	}
	ExternalPayerInfo struct {
		Name        string `db:"name" structs:"name,omitempty"`
		Phone       string `db:"phone" structs:"phone,omitempty"`
		BankName    string `db:"bank_name" structs:"bank_name,omitempty"`
		BankAccount string `db:"bank_account" structs:"bank_account,omitempty"`
	}
)
