package pg

import (
	"github.com/jmoiron/sqlx"
	"payment-service/repository"
)

type pgRepo struct {
	DB *sqlx.DB
}

// NewPGRepository init db connection to PpostGresSQL
func NewPGRepository(db *sqlx.DB) repository.IRepo {
	return &pgRepo{
		DB: db,
	}
}

// GetDB returns using sqlx.DB
func (pg *pgRepo) GetDB() *sqlx.DB {
	return pg.DB
}
