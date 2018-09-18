package model

import (
	"time"
)

// BaseModel : Use for all model
type BaseModel struct {
	CreatedAt *time.Time `db:"created_at" structs:"created_at"`
	UpdatedAt *time.Time `db:"updated_at" structs:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at" structs:"deleted_at"`
}
