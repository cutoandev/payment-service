package bus

import (
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"bitbucket.org/exgo-microservices/exgo-security/auth"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"encoding/json"
	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo"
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
type BUS struct {
	Repo       repository.IRepo
	CtxTimeout time.Duration
	Authen     auth.JWT
	Locale     string
	TokenInfo  modelSE.TokenInfo
	TokenStr   string
}

// IBUS defines interface business of order
type IBUS interface {
	GetCtxTimeout() time.Duration
	InitDataForHandler(c echo.Context)
	GetLocale() string
	GetTokenInfo() modelSE.TokenInfo
	GetTokenStr() string

	CalculateBaseReceipt(c echo.Context, token modelSE.TokenInfo, info req.EstimateInfo) res.Response
	CalculateExtraReceipt(c echo.Context, token modelSE.TokenInfo, info req.EstimateInfo) res.Response
	CreateWallet(c echo.Context, token modelSE.TokenInfo, info req.WalletInfo) res.Response
	TopupWallet(c echo.Context, token modelSE.TokenInfo, info req.TopupInfo) res.Response
	ConfirmReceipt(c echo.Context, token modelSE.TokenInfo, info req.ConfirmReceipt) res.Response
	CompleteOrder(c echo.Context, token modelSE.TokenInfo, info req.CompleteOrder) res.Response
	CancelOrder(c echo.Context, token modelSE.TokenInfo, infoReq req.CancelOrder) res.Response
	GetListTransactionOfUser(c echo.Context, token modelSE.TokenInfo, usID string, paramsReq req.FilterParams) res.Response
	GetTopupTransactionHistoriesByFilter(c echo.Context, token modelSE.TokenInfo, paramsReq req.FilterParams) res.Response
	GetWalletInfo(c echo.Context, token modelSE.TokenInfo, usID string, role cmEnum.UserRole) res.Response
}

// NewBUS init BUS for order
func NewBUS(bus BUS) IBUS {
	return &bus
}

func (bus *BUS) InitDataForHandler(c echo.Context) {
	bus.Locale = c.Request().Header.Get("Accept-Language")
	bus.TokenInfo = auth.DecodeToken(c.Get("user"))
	bus.TokenStr = c.Get("user").(*jwt.Token).Raw
}

func (bus *BUS) GetCtxTimeout() time.Duration {
	return bus.CtxTimeout
}
func (bus *BUS) GetLocale() string {
	return bus.Locale
}
func (bus *BUS) GetTokenInfo() modelSE.TokenInfo {
	return bus.TokenInfo
}
func (bus *BUS) GetTokenStr() string {
	return bus.TokenStr
}

func ParseTokenToStr(token modelSE.TokenInfo) string {
	info, _ := json.Marshal(map[string]interface{}{"info": token})
	return string(info)
}

func ParseDocumentsToStr(docs []string) string {
	info, _ := json.Marshal(map[string]interface{}{"documents": docs})
	return string(info)
}
