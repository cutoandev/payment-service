package http

import (
	"bitbucket.org/exgo-microservices/exgo-security/ability"
	"bitbucket.org/exgo-microservices/exgo-security/auth"
	"context"
	"github.com/asaskevich/govalidator"
	"github.com/labstack/echo"
	"net/http"
	"payment-service/bus"
	"payment-service/config/lang"
	"payment-service/model/enum"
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
	// Lock receipt cost for order
	v.PATCH("/receipt/:id/lock", h.LockReceipt, JWTConfig)
}

// EstimateOrderPrice will return cost of order
// Create new receipt or update exist receipt of order if receipt was not locked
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

// LockReceipt will change status of receipt to Locked
func (h *PaymentHandler) LockReceipt(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	rcID := c.Param("id")

	if !ability.CanAccess(tokenInfo, enum.ShipperRole.String(), "Payment_LockReceipt") {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}

	result := h.BUS.LockReceipt(ctx, tokenInfo, rcID)
	return c.JSON(result.Status, result)
}
