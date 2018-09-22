package http

import (
	"bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"bitbucket.org/exgo-microservices/exgo-security/ability"
	"bitbucket.org/exgo-microservices/exgo-security/auth"
	"context"
	"github.com/asaskevich/govalidator"
	"github.com/labstack/echo"
	"net/http"
	"os"
	"payment-service/bus"
	"payment-service/config/lang"
	"payment-service/model/req"
	"payment-service/model/res"
)

// PaymentHandler : Is struct was used for payment handler
type PaymentHandler struct {
	BUS bus.IBUS
}

// NewHTTPPaymentHandler init new HTTP handler
func NewHTTPPaymentHandler(v *echo.Group, h PaymentHandler) {
	JWTConfig := auth.GetJWTConfig()

	// Estimate cost for order
	v.POST("/estimate", h.EstimateOrderPrice, JWTConfig)
	// Create wallet for user
	v.POST("/wallet", h.CreateWallet, JWTConfig)
	// Create wallet for user
	v.PATCH("/wallet/topup", h.TopupWallet, JWTConfig)
}

// EstimateOrderPrice will return cost of order
func (h *PaymentHandler) EstimateOrderPrice(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))

	if !ability.CanAccess(tokenInfo, enum.ShipperRole.String(), "Payment_EstimateOrderPrice") {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}

	// Binding & validate
	estimateReq := req.EstimateInfo{}
	if err := c.Bind(&estimateReq); err != nil {
		return c.JSON(http.StatusBadRequest, res.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		})
	}

	// Validate request data
	_, errVal := govalidator.ValidateStruct(estimateReq)
	if errVal != nil {
		return c.JSON(http.StatusNotAcceptable, res.Response{
			Status:  http.StatusNotAcceptable,
			Message: errVal.Error(),
		})
	}

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}

	result := h.BUS.EstimateOrderPrice(ctx, tokenInfo, estimateReq)
	return c.JSON(result.Status, result)
}

// CreateWallet will return cost of order
func (h *PaymentHandler) CreateWallet(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))

	// Check internal calling
	if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}

	// Binding & validate
	walletReq := req.WalletInfo{}
	if err := c.Bind(&walletReq); err != nil {
		return c.JSON(http.StatusBadRequest, res.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		})
	}

	// Validate request data
	_, errVal := govalidator.ValidateStruct(walletReq)
	if errVal != nil {
		return c.JSON(http.StatusNotAcceptable, res.Response{
			Status:  http.StatusNotAcceptable,
			Message: errVal.Error(),
		})
	}

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}

	result := h.BUS.CreateWallet(ctx, tokenInfo, walletReq)
	return c.JSON(result.Status, result)
}

// CreateWallet will return cost of order
func (h *PaymentHandler) TopupWallet(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))

	// Check permission
	if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") &&
		!tokenInfo.IsManagerUser() {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}

	// Binding & validate
	topupReq := req.TopupInfo{}
	if err := c.Bind(&topupReq); err != nil {
		return c.JSON(http.StatusBadRequest, res.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		})
	}

	// Validate request data
	_, errVal := govalidator.ValidateStruct(topupReq)
	if errVal != nil {
		return c.JSON(http.StatusNotAcceptable, res.Response{
			Status:  http.StatusNotAcceptable,
			Message: errVal.Error(),
		})
	}

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}

	result := h.BUS.TopupWallet(ctx, tokenInfo, topupReq)
	return c.JSON(result.Status, result)
}
