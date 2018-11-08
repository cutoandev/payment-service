package repository

import (
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"context"
	"github.com/jmoiron/sqlx"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/repository/model"
)

// IRepo defines interface funcs for order repository
type IRepo interface {
	GetDB() *sqlx.DB
	GetVehiclePaymentInfoByRole(ctx context.Context, vhType string, role cmEnum.UserRole) (info *model.VehiclePaymentInfo, getErr bool)
	GetWalletByUser(ctx context.Context, userID string, userRole string) (info *model.Wallet, getErr bool)
	GetTranHistoryByReceiptIDAndTranType(ctx context.Context, odID string, exType enum.TransactionType) (rs *model.TransactionHistory, getErr bool)
	GetTransHistoriesOfUser(ctx context.Context, usID string, paramsReq req.FilterParams) (rs []*model.TransactionHistory, getErr bool)
	GetTopupTransHistoriesByFilter(ctx context.Context, paramsReq req.FilterParams) (rs []*model.TopupTransactionHistory, getErr bool)
	GetTotalTopupTransHistoriesByFilter(ctx context.Context, paramsReq req.FilterParams) (count int, getErr bool)

	CreateWallet(ctx context.Context, tx *sqlx.Tx, wl model.Wallet) bool
	CreateEstimationHistory(ctx context.Context, tx *sqlx.Tx, estHistory model.EstimationHistory) bool
	CreateTransactionHistory(ctx context.Context, tx *sqlx.Tx, ts model.TransactionHistory) bool

	UpdateBalanceWallet(ctx context.Context, tx *sqlx.Tx, wl model.Wallet, money float64, blType enum.BalanceType) bool
}
