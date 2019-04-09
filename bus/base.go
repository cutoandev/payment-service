package bus

import (
	cmContext "bitbucket.org/exgo-microservices/exgo-common/context"
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"bitbucket.org/exgo-microservices/exgo-security/auth"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"encoding/json"
	"github.com/jmoiron/sqlx"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository"
	"payment-service/repository/model"
	"time"
)

const ExgoWalletID = "exgo"

var SysWallet = model.Wallet{
	ID:       "system",
	UserID:   "system",
	UserRole: cmEnum.AdminRole.Str(),
	UserName: "System",
}

// BUS uses for BUS
type (
	BUS struct {
		Repo       repository.IRepo
		CtxTimeout time.Duration
		Authen     auth.JWT
	}

	Wallets struct {
		ShipperWallet       *model.Wallet
		DriverWallet        *model.Wallet
		TruckOperatorWallet *model.Wallet
		ExgoWallet          *model.Wallet
	}
)

// IBUS defines interface business of order
type IBUS interface {
	GetCtxTimeout() time.Duration

	CalculateBaseReceipt(c cmContext.CustomContext, info req.EstimateInfo) res.Response
	CalculateExtraReceipt(c cmContext.CustomContext, info req.EstimateInfo) res.Response
	CreateWallet(c cmContext.CustomContext, info req.WalletInfo) res.Response
	TopupWallet(c cmContext.CustomContext, info req.TopupInfo) res.Response
	ConfirmReceipt(c cmContext.CustomContext, info req.ConfirmReceipt) res.Response
	CompleteOrder(c cmContext.CustomContext, info req.CompleteOrder) res.Response
	CancelOrder(c cmContext.CustomContext, infoReq req.CancelOrder) res.Response
	GetListTransactionOfUser(c cmContext.CustomContext, usID string, paramsReq req.FilterParams) res.Response
	GetTopupTransactionHistoriesByFilter(c cmContext.CustomContext, paramsReq req.FilterParams) res.Response
	GetWalletInfo(c cmContext.CustomContext, usID string, role cmEnum.UserRole) res.Response
	GetPaymentSettingInfo(c cmContext.CustomContext, vehicleType string) res.Response
	UpdatePaymentSettingData(c cmContext.CustomContext, settingReq req.PaymentSetting) res.Response
}

// NewBUS init BUS for order
func NewBUS(bus BUS) IBUS {
	return &bus
}

func (bus *BUS) GetCtxTimeout() time.Duration {
	return bus.CtxTimeout
}

func ParseTokenToStr(token modelSE.TokenInfo) string {
	info, _ := json.Marshal(map[string]interface{}{"info": token})
	return string(info)
}

func ParseDocumentsToStr(docs []string) string {
	info, _ := json.Marshal(map[string]interface{}{"documents": docs})
	return string(info)
}

func RollbackTx(c cmContext.CustomContext, tx *sqlx.Tx, transactionName *string) {
	if tx != nil && transactionName != nil && *transactionName != "" {
		if err := tx.Rollback(); err != nil {
			log.ErrorfCtx(c, "Rollback transaction: %s! Error: %+v", *transactionName, err)
		}
	}
}
