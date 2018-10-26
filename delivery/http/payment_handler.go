package http

import (
	"bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"bitbucket.org/exgo-microservices/exgo-security/ability"
	"bitbucket.org/exgo-microservices/exgo-security/auth"
	"context"
	"encoding/json"
	"github.com/asaskevich/govalidator"
	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo"
	"net/http"
	"os"
	"payment-service/bus"
	"payment-service/config/lang"
	"payment-service/model/req"
	"payment-service/model/res"
	"strconv"
)

// PaymentHandler : Is struct was used for payment handler
type PaymentHandler struct {
	BUS bus.IBUS
}

// NewHTTPPaymentHandler init new HTTP handler
func NewHTTPPaymentHandler(v *echo.Group, h PaymentHandler) {
	JWTConfig := auth.GetJWTConfig()

	// Estimate cost for order
	v.POST("/calculate/receipt/base", h.CalculateBaseReceipt, JWTConfig)
	// Calculate extra fee before complete order
	v.POST("/calculate/receipt/extra", h.CalculateExtraReceipt, JWTConfig)
	// Create wallet for user
	v.POST("/wallet/create", h.CreateWallet, JWTConfig)
	// Topup for wallet
	v.PATCH("/wallet/topup", h.TopupWallet, JWTConfig)
	// Send $ from Shipper's available balance wallet to Exgo's available balance wallet for holding
	v.POST("/receipt/confirm", h.ConfirmReceipt, JWTConfig)
	// Send $ to wallet
	v.POST("/order/complete", h.CompleteOrder, JWTConfig)
	// Send $ back to shipper wallet
	v.POST("/order/cancel", h.CancelOrder, JWTConfig)
	// Get transaction histories of user
	v.GET("/transaction/history", h.GetTransactionHistoriesOfUser, JWTConfig)
	// Get transaction histories of user
	v.GET("/transaction/history/topup", h.GetTopupTransactionHistoriesByFilter, JWTConfig)
	// Get wallet info
	v.GET("/wallet", h.GetWalletInfo, JWTConfig)
}

// CalculateBaseReceipt will return cost of order
func (h *PaymentHandler) CalculateBaseReceipt(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)

	if !ability.CanAccess(tokenInfo, enum.ShipperRole.String(), "Payment_CalculateBaseReceipt") {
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
	if len(estimateReq.Schedules) < 2 {
		return c.JSON(http.StatusNotAcceptable, res.Response{
			Status:  http.StatusNotAcceptable,
			Message: string(lang.I18n().T(locale, "res_msg.missing_info")),
		})
	}

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}

	result := h.BUS.CalculateBaseReceipt(ctx, tokenInfo, estimateReq)
	return c.JSON(result.Status, result)
}

// CalculateExtraReceipt will return extra fee
func (h *PaymentHandler) CalculateExtraReceipt(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)

	if !ability.CanAccess(tokenInfo, enum.DriverRole.String(), "Payment_CalculateExtraReceipt") &&
		tokenInfo.IsManagerUser() {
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
	if len(estimateReq.Schedules) < 2 {
		return c.JSON(http.StatusNotAcceptable, res.Response{
			Status:  http.StatusNotAcceptable,
			Message: string(lang.I18n().T(locale, "res_msg.missing_info")),
		})
	}

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}

	result := h.BUS.CalculateExtraReceipt(ctx, tokenInfo, estimateReq)
	return c.JSON(result.Status, result)
}

// CreateWallet will return cost of order
func (h *PaymentHandler) CreateWallet(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)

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
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)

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

// CompleteOrder will send $ to driver
func (h *PaymentHandler) CompleteOrder(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)

	// Check permission
	if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") &&
		!tokenInfo.IsDriver() && !tokenInfo.IsManagerUser() {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}

	// Binding & validate
	odReq := req.CompleteOrder{}
	if err := c.Bind(&odReq); err != nil {
		return c.JSON(http.StatusBadRequest, res.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		})
	}

	// Validate request data
	_, errVal := govalidator.ValidateStruct(odReq)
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

	result := h.BUS.CompleteOrder(ctx, tokenInfo, odReq)
	return c.JSON(result.Status, result)
}

// CancelOrder will send $ back to shipper
func (h *PaymentHandler) CancelOrder(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)

	// Only for internal call
	if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") ||
		!tokenInfo.IsShipper() && !tokenInfo.IsManagerUser() {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}

	// Binding & validate
	odReq := req.CancelOrder{}
	if err := c.Bind(&odReq); err != nil {
		return c.JSON(http.StatusBadRequest, res.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		})
	}

	// Validate request data
	_, errVal := govalidator.ValidateStruct(odReq)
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

	result := h.BUS.CancelOrder(ctx, tokenInfo, odReq)
	return c.JSON(result.Status, result)
}

// Send $ from Shipper's available balance wallet to Exgo's available balance wallet for holding
func (h *PaymentHandler) ConfirmReceipt(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)

	// Check permission
	if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") && !tokenInfo.IsShipper() && !tokenInfo.IsManagerUser() {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}

	// Binding & validate
	odReq := req.ConfirmReceipt{}
	if err := c.Bind(&odReq); err != nil {
		return c.JSON(http.StatusBadRequest, res.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		})
	}

	// Validate request data
	_, errVal := govalidator.ValidateStruct(odReq)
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

	result := h.BUS.ConfirmReceipt(ctx, tokenInfo, odReq)
	return c.JSON(result.Status, result)
}

// Get transaction histories of user
func (h *PaymentHandler) GetTransactionHistoriesOfUser(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)
	userId := c.QueryParam("user_id")
	userRole := c.QueryParam("user_role")

	// Check permission
	if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") &&
		!tokenInfo.IsManagerUser() &&
		!ability.CanAccess(tokenInfo, enum.ShipperRole.String(), "Payment_GetTransactionHistories") {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}
	if tokenInfo.IsManagerUser() && (userId == "" || userRole == "") {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusNotAcceptable,
			Message: string(lang.I18n().T(locale, "res_msg.missing_info")),
		})
	}
	if tokenInfo.IsShipper() {
		userId = tokenInfo.UserID
		userRole = enum.ShipperRole.String()
	}

	// Get params from URL
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	sortType := c.QueryParam("sort_type")

	filtersJson := c.QueryParam("filters")
	filters := req.TransactionHistoriesFilter{}
	json.Unmarshal([]byte(filtersJson), &filters)

	paramsReq := req.FilterParams{
		Page:      page,
		PageSize:  pageSize,
		SortType:  sortType,
		StartDate: filters.StartDate,
		EndDate:   filters.EndDate,
	}

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}

	result := h.BUS.GetListTransactionOfUser(ctx, tokenInfo, userId, enum.GetUserRoleEnum(userRole), paramsReq)
	return c.JSON(result.Status, result)
}

// Get all transaction histories by filter
func (h *PaymentHandler) GetTopupTransactionHistoriesByFilter(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)

	// Check permission
	if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") && !tokenInfo.IsManagerUser() {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}

	// Get params from URL
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	sortBy := c.QueryParam("sort_by")
	sortType := c.QueryParam("sort_type")
	searchText := c.QueryParam("search_text")

	filtersJson := c.QueryParam("filters")
	filters := req.TransactionHistoriesFilter{}
	json.Unmarshal([]byte(filtersJson), &filters)

	paramsReq := req.FilterParams{
		Page:       page,
		PageSize:   pageSize,
		SortBy:     sortBy,
		SortType:   sortType,
		SearchText: searchText,
		StartDate:  filters.StartDate,
		EndDate:    filters.EndDate,
	}

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}

	result := h.BUS.GetTopupTransactionHistoriesByFilter(ctx, tokenInfo, paramsReq)
	return c.JSON(result.Status, result)
}

// Get wallet info
func (h *PaymentHandler) GetWalletInfo(c echo.Context) error {
	locale := c.Request().Header.Get("Accept-Language")
	h.BUS.SetLocate(locale)
	tokenInfo := auth.DecodeToken(c.Get("user"))
	h.BUS.SetToken(c.Get("user").(*jwt.Token).Raw)
	userId := c.QueryParam("user_id")
	userRole := c.QueryParam("user_role")

	// Check permission
	if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") &&
		!tokenInfo.IsManagerUser() &&
		!ability.CanAccess(tokenInfo, enum.ShipperRole.String(), "Payment_GetWalletInfo") {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusUnauthorized,
			Message: string(lang.I18n().T(locale, "res_msg.not_allow_to_access_api")),
		})
	}
	if tokenInfo.IsManagerUser() && (userId == "" || userRole == "") {
		return c.JSON(http.StatusUnauthorized, res.Response{
			Status:  http.StatusNotAcceptable,
			Message: string(lang.I18n().T(locale, "res_msg.missing_info")),
		})
	}
	if tokenInfo.IsShipper() {
		userId = tokenInfo.UserID
		userRole = enum.ShipperRole.String()
	}

	ctx := c.Request().Context()
	if ctx == nil {
		ctx = context.Background()
	}

	result := h.BUS.GetWalletInfo(ctx, tokenInfo, userId, enum.GetUserRoleEnum(userRole))
	return c.JSON(result.Status, result)
}
