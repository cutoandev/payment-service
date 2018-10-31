package model

type (

	// InternalPayer use to marshal JSON to store in DB
	InternalPayer struct {
		Info *InternalPayerInfo `json:"payer" structs:"payer"`
	}
	InternalPayerInfo struct {
		UserID   string `json:"user_id" structs:"user_id"`
		UserName string `json:"user_name" structs:"user_name"`
		Role     string `json:"role" structs:"role"`
	}

	// ExternalPayer use to marshal JSON to store in DB
	ExternalPayer struct {
		Info ExternalPayerInfo `json:"payer" structs:"payer"`
	}
	ExternalPayerInfo struct {
		Name        string `db:"name" structs:"name"`
		Phone       string `db:"phone" structs:"phone"`
		BankName    string `db:"bank_name" structs:"bank_name"`
		BankAccount string `db:"bank_account" structs:"bank_account"`
	}
)
