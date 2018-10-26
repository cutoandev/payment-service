package bus

import (
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"bitbucket.org/exgo-microservices/exgo-security/auth"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"encoding/json"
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
	UserRole: cmEnum.AdminRole.Int(),
}

// BUS uses for BUS
type BUS struct {
	Repo       repository.IRepo
	CtxTimeout time.Duration
	Authen     auth.JWT
	Locale     string
	Token      string
}

// IBUS defines interface business of order
type IBUS interface {
	SetLocate(locate string)
	SetToken(token string)

	CalculateBaseReceipt(ctx context.Context, token modelSE.TokenInfo, info req.EstimateInfo) res.Response
	CalculateExtraReceipt(ctx context.Context, token modelSE.TokenInfo, info req.EstimateInfo) res.Response
	CreateWallet(ctx context.Context, token modelSE.TokenInfo, info req.WalletInfo) res.Response
	TopupWallet(ctx context.Context, token modelSE.TokenInfo, info req.TopupInfo) res.Response
	ConfirmReceipt(ctx context.Context, token modelSE.TokenInfo, info req.ConfirmReceipt) res.Response
	CompleteOrder(ctx context.Context, token modelSE.TokenInfo, info req.CompleteOrder) res.Response
	CancelOrder(ctx context.Context, token modelSE.TokenInfo, infoReq req.CancelOrder) res.Response
	GetListTransactionOfUser(ctx context.Context, token modelSE.TokenInfo, usID string, role cmEnum.UserRole, paramsReq req.FilterParams) res.Response
	GetTopupTransactionHistoriesByFilter(ctx context.Context, token modelSE.TokenInfo, paramsReq req.FilterParams) res.Response
	GetWalletInfo(ctx context.Context, token modelSE.TokenInfo, usID string, role cmEnum.UserRole) res.Response
}

// NewBUS init BUS for order
func NewBUS(bus BUS) IBUS {
	return &bus
}

// SetLocate set locate from request
func (bus *BUS) SetLocate(locate string) {
	bus.Locale = locate
}

// SetToken set locate from request
func (bus *BUS) SetToken(token string) {
	bus.Token = token
}

func ParseTokenToStr(token modelSE.TokenInfo) string {
	info, _ := json.Marshal(map[string]interface{}{"info": token})
	return string(info)
}

func ParseDocumentsToStr(docs []string) string {
	info, _ := json.Marshal(map[string]interface{}{"documents": docs})
	return string(info)
}
