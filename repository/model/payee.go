package model

import "time"

type (
	// InternalPayer is table in DB
	InternalPayer struct {
		ID        string     `db:"id" structs:"id"`
		Name      string     `db:"name" structs:"name"`
		CreatedAt *time.Time `db:"created_at" structs:"created_at"`
	}

	// ExternalPayer is table in DB
	ExternalPayer struct {
		Name        string     `db:"name" structs:"name"`
		Phone       string     `db:"id" structs:"id"`
		BankName    string     `db:"id" structs:"id"`
		BankAccount string     `db:"id" structs:"id"`
		CreatedAt   *time.Time `db:"created_at" structs:"created_at"`
	}
)
