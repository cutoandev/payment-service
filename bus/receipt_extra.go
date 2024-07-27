package bus

import (
  cmContext "gitlab.com/greensys1/common/context"
  "gitlab.com/greensys1/common/lang"
  "gitlab.com/greensys1/common/log"
  cmMath "gitlab.com/greensys1/common/math"
  cmEnum "gitlab.com/greensys1/common/model/enum"
  "fmt"
  "github.com/fatih/structs"
  "net/http"
  "payment-service/model/req"
  "payment-service/model/res"
  "payment-service/repository/model"
)

// CalculateExtraReceipt will return extra fee list
func (bus *BUS) CalculateExtraReceipt(c *cmContext.CustomContext, reqData req.EstimateInfo) res.Response {
  log.InfofCtx(c, "Calculate extra receipt for order id: %s. Request data: %+v", reqData.OrderID, reqData)

  // Get payment info for driver
  pmInfoDriver, getErr := bus.Repo.GetPaymentSettingDataByRole(c, reqData.TrunkID, cmEnum.UserRoleDriver)
  if pmInfoDriver == nil || getErr {
    return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_payment_setting_data", c.GetLocale())
  }
  if !bus.createEstHistory(c, reqData, *pmInfoDriver) {
    return res.Message(http.StatusBadRequest, "res_msg.payment.calculate_extra_fee_fail", c.GetLocale())
  }

  return res.Data(http.StatusOK, "res_msg.payment.estimate_success", c.GetLocale(),
    map[string]interface{}{
      "driver":  structs.Map(bus.calculatePriceForExtraReceipt(c, reqData, *pmInfoDriver, cmEnum.UserRoleDriver)),
      "shipper": structs.Map(bus.calculatePriceForExtraReceipt(c, reqData, *pmInfoDriver, cmEnum.UserRoleShipper)),
    },
  )
}

// ------- Private Funcs -------

func (bus *BUS) calculatePriceForExtraReceipt(c *cmContext.CustomContext, reqData req.EstimateInfo, pmSetting model.PaymentSettingData, role cmEnum.UserRole) (exRc res.ExtraReceipt) {
  exRc.Version = pmSetting.Version
  BookingProfitFee := pmSetting.BookingFee + pmSetting.TruckOperatorProfit // % của Booking fee + Truck owner profit
  w := 0.0

  switch role {
  case cmEnum.UserRoleDriver:
    w = pmSetting.WaitingFee
  case cmEnum.UserRoleShipper:
    w = pmSetting.WaitingFee + pmSetting.WaitingFee*BookingProfitFee
  default:
    return
  }

  // 1: Waiting fee
  // NOTE: reqData.Schedules must be sorted
  for n := 0; n < len(reqData.Schedules); n++ {
    fee := cmMath.RoundUp((reqData.Schedules[n].WaitingMinutes-pmSetting.MaxWaitingMinutes)*w, 2)
    if fee < 0 {
      fee = 0.0
    }
    exRc.WaitingFees.Total += fee
    exRc.WaitingFees.List = append(exRc.WaitingFees.List, res.ExtraWaitingFee{
      ScheduleID: reqData.Schedules[n].ScheduleID,
      Minutes:    cmMath.RoundUp(reqData.Schedules[n].WaitingMinutes, 2),
      Fee:        fee,
      StatusText: string(
        lang.I18n().T(
          c.GetLocale(),
          fmt.Sprintf("res_msg.schedule.waiting.%s", reqData.Schedules[n].Status),
        ),
      ),
    })
  }
  exRc.WaitingFees.MaxWaitingMinutes = pmSetting.MaxWaitingMinutes
  exRc.WaitingFees.UnitPrice = pmSetting.WaitingFee

  // 2: Tip
  for n := 0; n < len(reqData.Tips); n++ {
    exRc.Tips.Total += reqData.Tips[n].Fee
    exRc.Tips.List = append(exRc.Tips.List, res.Tip{
      TimeStr: reqData.Tips[n].Time,
      Fee:     reqData.Tips[n].Fee,
    })
  }

  // 3: VAT
  exRc.VAT = cmMath.RoundUp((exRc.WaitingFees.Total+exRc.Tips.Total)*pmSetting.VAT, 2)

  // 4: Other fee
  for n := 0; n < len(reqData.OtherFees); n++ {
    exRc.OtherFees.Total += reqData.OtherFees[n].Fee
    exRc.OtherFees.List = append(exRc.OtherFees.List, res.ExtraOtherFee{
      Type:     reqData.OtherFees[n].Type,
      Name:     reqData.OtherFees[n].Name,
      Fee:      reqData.OtherFees[n].Fee,
      Note:     reqData.OtherFees[n].Note,
      FilesURL: reqData.OtherFees[n].FilesURL,
      TimeStr:  reqData.OtherFees[n].TimeStr,
    })
  }

  // 5: Total
  exRc.Total = cmMath.RoundUp(exRc.WaitingFees.Total+exRc.Tips.Total+exRc.VAT+exRc.OtherFees.Total, 2)
  return
}
