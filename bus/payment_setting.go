package bus

import (
  cmContext "gitlab.com/greensys1/common/context"
  "gitlab.com/greensys1/common/log"
  cmEnum "gitlab.com/greensys1/common/model/enum"
  "github.com/fatih/structs"
  "github.com/jinzhu/copier"
  "net/http"
  "payment-service/model/constant"
  "payment-service/model/req"
  "payment-service/model/res"
  "payment-service/repository/model"
)

// GetWalletInfo will return wallet info of user
func (bus *BUS) GetPaymentSettingInfo(c *cmContext.CustomContext, vehicleType string) res.Response {
  log.InfofCtx(c, "Get payment setting data.")
  // Get one payment setting
  if len(vehicleType) > 0 {
    rs, getErr := bus.Repo.GetPaymentSettingDataByRole(c, vehicleType, cmEnum.UserRoleDriver)
    if getErr {
      return res.Message(http.StatusBadRequest, "res_msg.payment.get_setting_fail", c.GetLocale())
    }
    // Prepare date for response
    rsPaymentSetting := res.PaymentSetting{}
    if err := copier.Copy(&rsPaymentSetting, rs); err != nil {
      log.ErrorfCtx(c, constant.CopierError, err, rs)
      return res.Message(http.StatusBadRequest, "res_msg.payment.get_setting_fail", c.GetLocale())
    }
    return res.Data(http.StatusOK, "res_msg.payment.get_setting_success", c.GetLocale(), structs.Map(rsPaymentSetting))
  }
  // Get all payment setting
  pmSettings, getErr := bus.Repo.GetAllPaymentSetting(c)
  if getErr {
    return res.Message(http.StatusBadRequest, "res_msg.payment.get_setting_fail", c.GetLocale())
  }
  // Prepare date for response
  rsPaymentSetting := res.PaymentSettings{}
  for _, pm := range pmSettings {
    tempSetting := res.PaymentSetting{}
    if err := copier.Copy(&tempSetting, pm); err != nil {
      log.ErrorfCtx(c, constant.CopierError, err, pm)
      return res.Message(http.StatusBadRequest, "res_msg.payment.get_setting_fail", c.GetLocale())
    }
    rsPaymentSetting.PaymentSettings = append(rsPaymentSetting.PaymentSettings, &tempSetting)
  }
  return res.Data(http.StatusOK, "res_msg.payment.get_setting_success", c.GetLocale(), structs.Map(rsPaymentSetting))
}

// UpdatePaymentSettingData will update payment setting data
func (bus *BUS) UpdatePaymentSettingData(c *cmContext.CustomContext, reqData req.PaymentSetting) res.Response {
  log.InfofCtx(c, "Update payment setting data. Request data: %+v", reqData)

  setting := model.PaymentSettingData{}
  if err := copier.Copy(&setting, reqData); err != nil {
    log.ErrorfCtx(c, constant.CopierError, err, reqData)
    return res.Message(http.StatusBadRequest, "res_msg.payment.update_setting_fail", c.GetLocale())
  }

  // Start transaction
  tx, txName := bus.Repo.GetDB().MustBegin(), ""
  defer RollbackTx(c, tx, &txName)

  // Delete payment setting
  if !bus.Repo.DeletePaymentSettingData(c, tx, setting) {
    txName = "bus.Repo.DeletePaymentSettingData"
    return res.Message(http.StatusBadRequest, "res_msg.payment.update_setting_fail", c.GetLocale())
  }
  // Insert new payment setting
  if !bus.Repo.InsertPaymentSettingData(c, tx, setting) {
    txName = "bus.Repo.InsertPaymentSettingData"
    return res.Message(http.StatusBadRequest, "res_msg.payment.update_setting_fail", c.GetLocale())
  }

  // Stop transaction
  err := tx.Commit()
  if err != nil {
    log.ErrorCtx(c, err)
    return res.Message(http.StatusBadRequest, "res_msg.payment.update_setting_fail", c.GetLocale())
  }
  return res.Message(http.StatusOK, "res_msg.payment.update_setting_success", c.GetLocale())
}
