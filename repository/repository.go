package repository

import (
	"context"
	"github.com/jmoiron/sqlx"
	"payment-service/repository/model"
)

// IRepo defines interface funcs for order repository
type IRepo interface {
	GetDB() *sqlx.DB
	GetPaymentInfoByID(ctx context.Context, id string) (info *model.VehiclePaymentInfo, getErr bool)
	GetReceiptByID(ctx context.Context, odID string) (rc *model.Receipt, getErr bool)
	GetReceiptByOrderID(ctx context.Context, odID string) (rc *model.Receipt, getErr bool)

	CreateReceipt(ctx context.Context, tx *sqlx.Tx, receipt model.Receipt) bool
	CreateEstimationHistory(ctx context.Context, tx *sqlx.Tx, estHistory model.EstimationHistory) bool

	LockReceipt(ctx context.Context, tx *sqlx.Tx, rcID string) bool
	RemoveReceiptByOrderID(ctx context.Context, tx *sqlx.Tx, odID string) bool
}
