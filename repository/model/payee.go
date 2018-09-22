package model

import "time"

type (
	// InternalPayer is table in DB
	InternalPayer struct {
		UserID    string     `db:"user_id" structs:"user_id"`
		Name      string     `db:"name" structs:"name"`
		CreatedAt *time.Time `db:"created_at" structs:"created_at"`
	}

	// ExternalPayer is table in DB
	ExternalPayer struct {
		Name        string     `db:"name" structs:"name"`
		Phone       string     `db:"phone" structs:"phone"`
		BankName    string     `db:"bank_name" structs:"bank_name"`
		BankAccount string     `db:"bank_account" structs:"bank_account"`
		CreatedAt   *time.Time `db:"created_at" structs:"created_at"`
	}
)
