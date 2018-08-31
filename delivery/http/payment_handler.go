package http

import (
	"payment-service/bus"
	"context"
	"net/http"
	"github.com/labstack/echo"
)

// PaymentHandler : Is struct was used for company handler
type PaymentHandler struct {
	PaymentBUS bus.CompanyBUSI
}

// NewHTTPCompanyHandler init new HTTP handler
func NewHTTPCompanyHandler(v *echo.Group, h PaymentHandler) {
	// Calculate cost for order
	v.GET("/calculate", h.CalculateOrderCost)
}

// CalculateOrderCost will return cost of order
func (h *PaymentHandler) CalculateOrderCost(c echo.Context) error {
	// locale := c.Request().Header.Get("Accept-Language")
	// taxCode := strings.TrimSpace(c.QueryParam("tax"))

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}
	// Call third-party API to get info
	// result := h.PaymentBUS.GetCompanyInformation(ctx, taxCode)
	// return c.JSON(result.Status, result)
	return c.JSON(http.StatusAccepted,"")
}
