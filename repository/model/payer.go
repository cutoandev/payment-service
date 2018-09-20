package model

import "time"

type (
	// InternalPayer is table in DB
	Payer struct {
		ID        string     `db:"id" structs:"id"`
		Name      string     `db:"name" structs:"name"`
		CreatedAt *time.Time `db:"created_at" structs:"created_at"`
	}
)
