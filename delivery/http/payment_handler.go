package http

import (
  cmContext "gitlab.com/greensys1/common/context"
  "gitlab.com/greensys1/common/govalidator"
  "gitlab.com/greensys1/common/lang"
  "gitlab.com/greensys1/common/log"
  "gitlab.com/greensys1/common/model/enum"
  cmEnum "gitlab.com/greensys1/common/model/enum"
  "gitlab.com/greensys1/security/ability"
  "gitlab.com/greensys1/security/auth"
  "encoding/json"
  "github.com/labstack/echo/v4"
  "net/http"
  "os"
  "payment-service/bus"
  "payment-service/model/constant"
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

  // --- Payment setting data ---
  // Get payment setting data
  v.GET("/payment/setting", h.GetPaymentSetting, JWTConfig)
  // Update payment setting data
  v.PATCH("/payment/setting", h.UpdatePaymentSettingData, JWTConfig)
}

// CalculateBaseReceipt will return cost of order
func (h *PaymentHandler) CalculateBaseReceipt(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()

  if !ability.CanAccess(cusCtx.GetTokenInfo(), cmEnum.UserRoleShipper.Str(), "Payment_CalculateBaseReceipt") &&
    !ability.CanAccess(cusCtx.GetTokenInfo(), cmEnum.UserRoleCarrier.Str(), "Payment_CalculateBaseReceipt") {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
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
  _, errVal := govalidator.ValidateStruct(estimateReq, cusCtx.GetLocale())
  if errVal != nil {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: errVal.Error(),
    })
  }
  if len(estimateReq.Schedules) < 2 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.missing_info")),
    })
  }

  result := h.BUS.CalculateBaseReceipt(cusCtx, estimateReq)
  return c.JSON(result.Status, result)
}

// CalculateExtraReceipt will return extra fee
func (h *PaymentHandler) CalculateExtraReceipt(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()

  if !ability.CanAccess(cusCtx.GetTokenInfo(), cmEnum.UserRoleDriver.Str(), "Payment_CalculateExtraReceipt") &&
    cusCtx.GetTokenInfo().IsManagerUser() {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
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
  _, errVal := govalidator.ValidateStruct(estimateReq, cusCtx.GetLocale())
  if errVal != nil {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: errVal.Error(),
    })
  }

  result := h.BUS.CalculateExtraReceipt(cusCtx, estimateReq)
  return c.JSON(result.Status, result)
}

// CreateWallet will return cost of order
func (h *PaymentHandler) CreateWallet(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()
  // Check internal calling
  if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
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
  _, errVal := govalidator.ValidateStruct(walletReq, cusCtx.GetLocale())
  if errVal != nil {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: errVal.Error(),
    })
  }

  result := h.BUS.CreateWallet(cusCtx, walletReq)
  return c.JSON(result.Status, result)
}

// CreateWallet will return cost of order
func (h *PaymentHandler) TopupWallet(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()
  // Check permission
  if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") &&
    !cusCtx.GetTokenInfo().IsManagerUser() {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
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
  _, errVal := govalidator.ValidateStruct(topupReq, cusCtx.GetLocale())
  if errVal != nil {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: errVal.Error(),
    })
  }

  result := h.BUS.TopupWallet(cusCtx, topupReq)
  return c.JSON(result.Status, result)
}

// CompleteOrder will send $ to driver
func (h *PaymentHandler) CompleteOrder(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()
  // Check permission
  if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") &&
    !cusCtx.GetTokenInfo().IsDriver() && !cusCtx.GetTokenInfo().IsManagerUser() {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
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
  _, errVal := govalidator.ValidateStruct(odReq, cusCtx.GetLocale())
  if errVal != nil {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: errVal.Error(),
    })
  }

  result := h.BUS.CompleteOrder(cusCtx, odReq)
  return c.JSON(result.Status, result)
}

// CancelOrder will send $ back to shipper
func (h *PaymentHandler) CancelOrder(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()
  // Only for internal call
  if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") &&
    !cusCtx.GetTokenInfo().IsShipper() && !cusCtx.GetTokenInfo().IsDriver() &&
    !cusCtx.GetTokenInfo().IsCarrier() && !cusCtx.GetTokenInfo().IsManagerUser() {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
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
  _, errVal := govalidator.ValidateStruct(odReq, cusCtx.GetLocale())
  if errVal != nil {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: errVal.Error(),
    })
  }

  result := h.BUS.CancelOrder(cusCtx, odReq)
  return c.JSON(result.Status, result)
}

// Send $ from Shipper's available balance wallet to Exgo's available balance wallet for holding
func (h *PaymentHandler) ConfirmReceipt(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()
  // Check permission
  if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") && !cusCtx.GetTokenInfo().IsShipper() &&
    !cusCtx.GetTokenInfo().IsCarrier() && !cusCtx.GetTokenInfo().IsManagerUser() {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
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
  _, errVal := govalidator.ValidateStruct(odReq, cusCtx.GetLocale())
  if errVal != nil {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: errVal.Error(),
    })
  }

  result := h.BUS.ConfirmReceipt(cusCtx, odReq)
  return c.JSON(result.Status, result)
}

// Get transaction histories of user
func (h *PaymentHandler) GetTransactionHistoriesOfUser(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()

  // Check permission
  if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") &&
    !cusCtx.GetTokenInfo().IsManagerUser() &&
    !ability.CanAccess(cusCtx.GetTokenInfo(), cmEnum.UserRoleShipper.Str(), "Payment_GetTransactionHistories") {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
    })
  }

  userId := c.QueryParam("user_id")
  if cusCtx.GetTokenInfo().IsManagerUser() && (userId == "") {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.missing_info")),
    })
  }
  if cusCtx.GetTokenInfo().IsShipper() {
    userId = cusCtx.GetTokenInfo().UserID
  }

  // Get params from URL
  page, _ := strconv.Atoi(c.QueryParam("page"))
  pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
  sortType := c.QueryParam("sort_type")

  filtersJson := c.QueryParam("filters")
  filters := req.TransactionHistoriesFilter{}
  if len(filtersJson) > 0 {
    if err := json.Unmarshal([]byte(filtersJson), &filters); err != nil {
      log.ErrorfCtx(cusCtx, constant.JsonUnmarshalError, err, filters)
    }
  }

  paramsReq := req.FilterParams{
    Page:      page,
    PageSize:  pageSize,
    SortType:  sortType,
    StartDate: filters.StartDate,
    EndDate:   filters.EndDate,
  }

  result := h.BUS.GetListTransactionOfUser(cusCtx, userId, paramsReq)
  return c.JSON(result.Status, result)
}

// Get all transaction histories by filter
func (h *PaymentHandler) GetTopupTransactionHistoriesByFilter(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()

  // Check permission
  if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") && !cusCtx.GetTokenInfo().IsManagerUser() {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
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
  if err := json.Unmarshal([]byte(filtersJson), &filters); err != nil {
    log.ErrorfCtx(cusCtx, constant.JsonUnmarshalError, err, filters)
  }

  paramsReq := req.FilterParams{
    Page:       page,
    PageSize:   pageSize,
    SortBy:     sortBy,
    SortType:   sortType,
    SearchText: searchText,
    StartDate:  filters.StartDate,
    EndDate:    filters.EndDate,
  }

  result := h.BUS.GetTopupTransactionHistoriesByFilter(cusCtx, paramsReq)
  return c.JSON(result.Status, result)
}

// Get wallet info
func (h *PaymentHandler) GetWalletInfo(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()
  userId := c.QueryParam("user_id")
  userRole := c.QueryParam("user_role")

  // Check permission
  if c.Request().Header.Get("Token-Internal") != os.Getenv("TOKEN_INTERNAL") &&
    !cusCtx.GetTokenInfo().IsManagerUser() &&
    !ability.CanAccess(cusCtx.GetTokenInfo(), cmEnum.UserRoleShipper.Str(), "Payment_GetWalletInfo") {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
    })
  }
  if cusCtx.GetTokenInfo().IsManagerUser() && (userId == "" || userRole == "") {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.missing_info")),
    })
  }
  if cusCtx.GetTokenInfo().IsShipper() {
    userId = cusCtx.GetTokenInfo().UserID
    userRole = cmEnum.UserRoleShipper.Str()
  }

  result := h.BUS.GetWalletInfo(cusCtx, userId, enum.GetUserRoleEnum(userRole))
  return c.JSON(result.Status, result)
}

// Get payment setting info
func (h *PaymentHandler) GetPaymentSetting(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()

  // Check permission
  if !cusCtx.GetTokenInfo().IsAdmin() {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
    })
  }

  result := h.BUS.GetPaymentSettingInfo(cusCtx, c.QueryParam("vehicle_type"))
  return c.JSON(result.Status, result)
}

// Update Payment Setting Data
func (h *PaymentHandler) UpdatePaymentSettingData(c echo.Context) error {
  cusCtx, cancel, errMsg := cmContext.InitCustomCtx(c, h.BUS.GetCtxTimeout())
  if len(errMsg) > 0 {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.has_error")),
    })
  }
  defer cancel()

  // Check permission
  if !cusCtx.GetTokenInfo().IsAdmin() {
    return c.JSON(http.StatusUnauthorized, res.Response{
      Status:  http.StatusUnauthorized,
      Message: string(lang.I18n().T(cusCtx.GetLocale(), "res_msg.not_allow_to_access_api")),
    })
  }

  // Binding & validate
  settingReq := req.PaymentSetting{}
  if err := c.Bind(&settingReq); err != nil {
    return c.JSON(http.StatusBadRequest, res.Response{
      Status:  http.StatusBadRequest,
      Message: err.Error(),
    })
  }

  // Validate request data
  _, errVal := govalidator.ValidateStruct(settingReq, cusCtx.GetLocale())
  if errVal != nil {
    return c.JSON(http.StatusNotAcceptable, res.Response{
      Status:  http.StatusNotAcceptable,
      Message: errVal.Error(),
    })
  }

  result := h.BUS.UpdatePaymentSettingData(cusCtx, settingReq)
  return c.JSON(result.Status, result)
}
