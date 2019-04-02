package repository

import (
	cmContext "bitbucket.org/exgo-microservices/exgo-common/context"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"github.com/jmoiron/sqlx"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/repository/model"
)

// IRepo defines interface funcs for order repository
type IRepo interface {
	GetDB() *sqlx.DB
	GetPaymentSettingDataByRole(c cmContext.CustomContext, vhType string, role cmEnum.UserRole) (info *model.PaymentSettingData, getErr bool)
	GetAllPaymentSetting(c cmContext.CustomContext) (rs []*model.PaymentSettingData, getErr bool)
	GetWalletByUser(c cmContext.CustomContext, userID string, userRole string) (info *model.Wallet, getErr bool)
	GetTranHistoryByReceiptIDAndTranType(c cmContext.CustomContext, odID string, exType enum.TransactionType) (rs *model.TransactionHistory, getErr bool)
	GetTransHistoriesOfUser(c cmContext.CustomContext, usID string, paramsReq req.FilterParams) (rs []*model.TransactionHistory, getErr bool)
	GetTopupTransHistoriesByFilter(c cmContext.CustomContext, paramsReq req.FilterParams) (rs []*model.TopupTransactionHistory, getErr bool)
	GetTotalTopupTransHistoriesByFilter(c cmContext.CustomContext, paramsReq req.FilterParams) (count int, getErr bool)

	CreateWallet(c cmContext.CustomContext, tx *sqlx.Tx, wl model.Wallet) bool
	CreateEstimationHistory(c cmContext.CustomContext, tx *sqlx.Tx, estHistory model.EstimationHistory) bool
	CreateTransactionHistory(c cmContext.CustomContext, tx *sqlx.Tx, ts model.TransactionHistory) bool

	UpdateBalanceWallet(c cmContext.CustomContext, tx *sqlx.Tx, wl model.Wallet, money float64, blType enum.BalanceType) bool
	InsertPaymentSettingData(c cmContext.CustomContext, tx *sqlx.Tx, setting model.PaymentSettingData) bool

	DeletePaymentSettingData(c cmContext.CustomContext, tx *sqlx.Tx, setting model.PaymentSettingData) bool
}
