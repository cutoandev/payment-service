package bus

import (
  cmContext "gitlab.com/greensys1/common/context"
  "gitlab.com/greensys1/common/lang"
  "gitlab.com/greensys1/common/log"
  cmEnum "gitlab.com/greensys1/common/model/enum"
  "encoding/json"
  "github.com/fatih/structs"
  "github.com/jinzhu/copier"
  "github.com/jmoiron/sqlx"
  "github.com/lucsky/cuid"
  "net/http"
  "payment-service/model/constant"
  "payment-service/model/enum"
  "payment-service/model/req"
  "payment-service/model/res"
  "payment-service/repository/model"
)

type (
  UpdateMoneyForWalletParams struct {
    BalanceType      enum.BalanceType
    PayerWallet      *model.Wallet
    PayeeWallet      *model.Wallet
    Order            req.OrderBaseInfo
    ReceiptID        *string
    ChangeValue      float64
    TransactionType  string
    Description      string
    Documents        []string
    RequestInfo      string
    NotUpdateBalance bool
  }
)

// CreateWallet will create wallet for user
func (bus *BUS) CreateWallet(c *cmContext.CustomContext, info req.WalletInfo) res.Response {
  // Get exist wallet to validate
  exWallet, getErr := bus.Repo.GetWalletByUser(c, info.UserID, cmEnum.GetUserRoleEnum(info.UserRole).Str())
  if getErr {
    return res.Message(http.StatusBadRequest, "res_msg.has_error", c.GetLocale())
  }
  if exWallet != nil {
    return res.Message(http.StatusOK, "res_msg.wallet.already_existed", c.GetLocale())
  }

  newWallet := model.Wallet{
    ID:       cuid.New(),
    UserID:   info.UserID,
    UserRole: cmEnum.GetUserRoleEnum(info.UserRole).Str(),
    Status:   enum.ActiveWallet.Str(),
  }
  if !bus.Repo.CreateWallet(c, nil, newWallet) {
    return res.Message(http.StatusBadRequest, "res_msg.wallet.create_fail", c.GetLocale())
  }

  return res.Message(http.StatusOK, "res_msg.wallet.create_success", c.GetLocale())
}

// TopupWallet will topup wallet for user
func (bus *BUS) TopupWallet(c *cmContext.CustomContext, info req.TopupInfo) res.Response {
  // Init payer's wallet info. Here is CS
  payerWallet := &model.Wallet{
    UserID:   c.TokenInfo.UserID,
    UserName: c.TokenInfo.Name,
    UserRole: cmEnum.GetUserRoleEnum(c.TokenInfo.GetRole()).Str(),
  }

  // Get exist payee wallet to validate
  payeeWallet, errRs := bus.getWallet(c, info.UserID, cmEnum.GetUserRoleEnum(info.UserRole))
  if errRs != nil {
    return *errRs
  }

  // Start transaction
  tx, txName := bus.Repo.GetDB().MustBegin(), ""
  defer RollbackTx(c, tx, &txName)

  params := UpdateMoneyForWalletParams{
    BalanceType:     enum.BothBalanceType,
    PayerWallet:     payerWallet,
    PayeeWallet:     payeeWallet,
    ChangeValue:     info.Money,
    TransactionType: enum.TopupTransactionStatus.Str(),
    RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
    Description:     info.Description,
    Documents:       info.Documents,
  }

  switch cmEnum.GetUserRoleEnum(info.UserRole) {
  case cmEnum.UserRoleDriver:
    params.Order.DriverID = info.UserID
  case cmEnum.UserRoleShipper:
    params.Order.DriverID = info.UserID
  }

  errRs = bus.updateMoneyInWallet(c, tx, params)
  if errRs != nil {
    txName = "bus.updateMoneyInWallet"
    return *errRs
  }

  // Stop transaction
  err := tx.Commit()
  if err != nil {
    log.ErrorCtx(c, err)
    return res.Message(http.StatusBadRequest, "res_msg.wallet.topup_fail", c.GetLocale())
  }
  return res.Message(http.StatusOK, "res_msg.wallet.topup_success", c.GetLocale())
}

// GetWalletInfo will return wallet info of user
func (bus *BUS) GetWalletInfo(c *cmContext.CustomContext, usID string, role cmEnum.UserRole) res.Response {
  usWallet, errRs := bus.getWallet(c, usID, role)
  if errRs != nil {
    return *errRs
  }
  wlRs := &res.Wallet{}
  if err := copier.Copy(wlRs, usWallet); err != nil {
    log.ErrorfCtx(c, constant.CopierError, err, usWallet)
  }
  return res.Data(http.StatusOK, "res_msg.wallet.get_info_success", c.GetLocale(), structs.Map(wlRs))
}

// ------- Private Funcs -------

func (bus *BUS) getWallet(c *cmContext.CustomContext, userID string, role cmEnum.UserRole) (wl *model.Wallet, errRes *res.Response) {
  // Get exist wallet to validate
  exWallet, getErr := bus.Repo.GetWalletByUser(c, userID, role.Str())
  if getErr {
    return nil,
      &res.Response{
        Status:  http.StatusBadRequest,
        Message: string(lang.I18n().T(c.GetLocale(), "res_msg.has_error")),
      }
  }
  if exWallet == nil {
    msg := string(lang.I18n().T(c.GetLocale(), "res_msg.wallet.not_found"))
    switch role {
    case cmEnum.UserRoleDriver:
      msg = string(lang.I18n().T(c.GetLocale(), "res_msg.wallet.not_found_for_driver"))
    case cmEnum.UserRoleShipper:
      msg = string(lang.I18n().T(c.GetLocale(), "res_msg.wallet.not_found_for_shipper"))
    case cmEnum.UserRoleCarrier:
      msg = string(lang.I18n().T(c.GetLocale(), "res_msg.wallet.not_found_for_truck_operator"))
    }
    return exWallet, &res.Response{Status: http.StatusForbidden, Message: msg}
  }
  return exWallet, nil
}

func (bus *BUS) updateMoneyInWallet(c *cmContext.CustomContext, tx *sqlx.Tx, info UpdateMoneyForWalletParams) (errRes *res.Response) {
  tempTsHistory := model.TransactionHistory{
    ID:              cuid.New(),
    ShipperID:       &info.Order.ShipperID,
    DriverID:        &info.Order.DriverID,
    OrderID:         &info.Order.ID,
    ReceiptID:       info.ReceiptID,
    ChangeValue:     info.ChangeValue,
    TransactionType: info.TransactionType,
    Description:     info.Description,
    Documents:       ParseDocumentsToStr(info.Documents),
    RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
  }

  // Ví thanh toán
  payerInfo, _ := json.Marshal(
    model.InternalPayer{},
  )
  if info.PayerWallet != nil {
    payerInfo, _ = json.Marshal(
      model.InternalPayer{
        Info: &model.InternalPayerInfo{
          UserID:   info.PayerWallet.UserID,
          UserName: info.PayerWallet.UserName,
          Role:     info.PayerWallet.UserRole,
        },
      },
    )
  }
  tempTsHistory.Payer = string(payerInfo)

  // Ví thụ hưởng
  payeeInfo, _ := json.Marshal(
    model.InternalPayee{},
  )
  if info.PayeeWallet != nil {
    payeeInfo, _ = json.Marshal(
      model.InternalPayee{
        Info: &model.InternalPayeeInfo{
          UserID:   info.PayeeWallet.UserID,
          UserName: info.PayeeWallet.UserName,
          Role:     info.PayeeWallet.UserRole,
        },
      },
    )
    tempTsHistory.WalletID = &info.PayeeWallet.ID
    tempTsHistory.AvailableBalance = info.PayeeWallet.AvailableBalance
    tempTsHistory.LedgerBalance = info.PayeeWallet.LedgerBalance
  }
  tempTsHistory.Payee = string(payeeInfo)

  if !info.NotUpdateBalance {
    switch info.BalanceType {
    case enum.BothBalanceType:
      tempTsHistory.AvailableBalance += info.ChangeValue
      tempTsHistory.LedgerBalance += info.ChangeValue
    case enum.AvailableBalanceType:
      tempTsHistory.AvailableBalance += info.ChangeValue
    case enum.LedgerBalanceType:
      tempTsHistory.LedgerBalance += info.ChangeValue
    }
  }

  // Set payment type for creating transaction
  paymentType := ""
  switch cmEnum.GetPaymentTypeEnum(info.Order.PaymentType) {
  case cmEnum.PaymentTypeCash:
    paymentType = cmEnum.PaymentTypeCash.Str()
  case cmEnum.PaymentTypeTopup:
    paymentType = cmEnum.PaymentTypeTopup.Str()
  case cmEnum.PaymentTypeUnknown:
    paymentType = cmEnum.PaymentTypeUnknown.Str()
  }
  if len(paymentType) > 0 {
    tempTsHistory.PaymentType = &paymentType
  }

  if !bus.Repo.CreateTransactionHistory(c, tx, tempTsHistory) {
    if err := tx.Rollback(); err != nil {
      log.ErrorCtx(c, "Rollback CreateTransactionHistory()! Error:", err)
    }
    return &res.Response{
      Status:  http.StatusBadRequest,
      Message: string(lang.I18n().T(c.GetLocale(), "res_msg.transaction.create_fail")),
    }
  }

  // Not subtract order fee to wallet of shipper if order payment type is CASH
  if !info.NotUpdateBalance && !bus.Repo.UpdateBalanceWallet(c, tx, *info.PayeeWallet, info.ChangeValue, info.BalanceType) {
    if err := tx.Rollback(); err != nil {
      log.ErrorCtx(c, "Rollback UpdateBalanceWallet()! Error:", err)
    }
    return &res.Response{
      Status:  http.StatusBadRequest,
      Message: string(lang.I18n().T(c.GetLocale(), "res_msg.wallet.change_balance_fail")),
    }
  }
  return nil
}
