package bus

import (
  cmContext "gitlab.com/greensys1/common/context"
  "gitlab.com/greensys1/common/log"
  cmMath "gitlab.com/greensys1/common/math"
  cmEnum "gitlab.com/greensys1/common/model/enum"
  "encoding/json"
  "github.com/fatih/structs"
  "github.com/lucsky/cuid"
  "net/http"
  "payment-service/model/req"
  "payment-service/model/res"
  "payment-service/repository/model"
)

// CalculateBaseReceipt will return receipt fee without fee
func (bus *BUS) CalculateBaseReceipt(c *cmContext.CustomContext, reqData req.EstimateInfo) res.Response {
  log.InfofCtx(c, "Calculate base receipt for order id: %s. Request data: %+v", reqData.OrderID, reqData)

  // Get payment info for driver
  pmInfoDriver, getErr := bus.Repo.GetPaymentSettingDataByRole(c, reqData.TrunkID, cmEnum.UserRoleDriver)
  if pmInfoDriver == nil || getErr {
    return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_payment_setting_data", c.GetLocale())
  }
  if !bus.createEstHistory(c, reqData, *pmInfoDriver) {
    return res.Message(http.StatusBadRequest, "res_msg.payment.estimate_fail", c.GetLocale())
  }

  shRc := bus.calculateBaseReceiptForShipper(reqData, *pmInfoDriver)
  return res.Data(http.StatusOK, "res_msg.payment.estimate_success", c.GetLocale(),
    map[string]interface{}{
      "shipper": structs.Map(shRc),
      "driver":  structs.Map(bus.calculateBaseReceiptForDriver(reqData, *pmInfoDriver, shRc)),
    },
  )
}

// ------- Private Funcs -------

func (bus *BUS) calculateBaseReceiptForShipper(reqData req.EstimateInfo, pmSetting model.PaymentSettingData) (rs res.BaseReceipt) {
  rs.Version = pmSetting.Version
  BookingProfitFee := 1.0 + pmSetting.BookingFee + pmSetting.TruckOperatorProfit // % của Booking fee + Truck owner profit
  C := pmSetting.BaseFare * BookingProfitFee                                     // C'
  a := cmMath.RoundTo(pmSetting.UnitPrice*BookingProfitFee, -1)                  // a'
  at := cmMath.RoundTo(pmSetting.UnitTimePrice*BookingProfitFee, -1)             // at'
  O := pmSetting.StopFee * BookingProfitFee                                      // O'
  Y := 0.0                                                                       // Phần trăm tăng giá khi cầu vượt cung (chưa làm)

  // 1: Fare Breakdown
  fareBreakdown := res.FareBreakdown{}
  fareBreakdown.BaseFare = cmMath.RoundTo(C, 2) // C'
  fareBreakdown.Distance = res.DistanceFee{
    Distance:  reqData.Distance,
    UnitPrice: a,                                              // a'
    Fee:       cmMath.RoundTo((reqData.Distance/1000.0)*a, 2), // S*a'
  }
  fareBreakdown.RouteFee = cmMath.RoundTo((float64(reqData.ETA)/60)*at, 2)       // T*at'
  fareBreakdown.StopFee = cmMath.RoundTo(float64(len(reqData.Schedules)-2)*O, 2) // (D-2)*O'
  rs.FareBreakdown = fareBreakdown

  // 2: Surge
  rs.Surge = (fareBreakdown.BaseFare + fareBreakdown.Distance.Fee + fareBreakdown.RouteFee + fareBreakdown.StopFee) * Y // Sum(FareBreakdown)*Y

  // 3: Tip
  for n := 0; n < len(reqData.Tips); n++ {
    rs.TipFeeTotal += reqData.Tips[n].Fee
    rs.TipList = append(rs.TipList, res.Tip{
      TimeStr: reqData.Tips[n].Time,
      Fee:     reqData.Tips[n].Fee,
    })
  }

  // 4: Promotion
  promotionFee := -0.0 // Số âm

  subtotal := fareBreakdown.BaseFare + fareBreakdown.Distance.Fee + fareBreakdown.RouteFee + fareBreakdown.StopFee +
    rs.Surge + rs.TipFeeTotal + promotionFee // Sum(1,2,3,4)

  // -----------------------------------------------------------
  // 5: VAT 01
  rs.VAT = cmMath.RoundTo(subtotal*pmSetting.VAT, 2)

  rs.Total = cmMath.RoundTo(subtotal+rs.VAT, 2)
  return
}

func (bus *BUS) calculateBaseReceiptForDriver(reqData req.EstimateInfo, pmSetting model.PaymentSettingData, shRc res.BaseReceipt) (rs res.BaseReceipt) {
  rs.Version = pmSetting.Version
  C := pmSetting.BaseFare                      // C
  a := cmMath.RoundTo(pmSetting.UnitPrice, -2) // a
  O := pmSetting.StopFee                       // O

  // 1. You Receive-----------------------------------------------------------
  // a: Fare Breakdown
  fareBreakdown := res.FareBreakdown{}
  fareBreakdown.BaseFare = C // C
  fareBreakdown.Distance = res.DistanceFee{
    Distance:  reqData.Distance,
    UnitPrice: a,                                              // a
    Fee:       cmMath.RoundTo((reqData.Distance/1000.0)*a, 2), // S*a
  }
  fareBreakdown.RouteFee = cmMath.RoundTo((float64(reqData.ETA)/60)*pmSetting.UnitTimePrice, 0) // T*at
  fareBreakdown.StopFee = cmMath.RoundTo(float64(len(reqData.Schedules)-2)*O, 2)                // (D-2)*O
  rs.FareBreakdown = fareBreakdown
  sumFareBreakdown := fareBreakdown.BaseFare + fareBreakdown.Distance.Fee + fareBreakdown.RouteFee + fareBreakdown.StopFee

  // b: Truck owner fee
  truckOperatorFee := -sumFareBreakdown * pmSetting.TruckOperatorFee

  // c: Surge
  rs.Surge = shRc.Surge // = Surge shipper

  // d: Boost
  boost := 0.0 // Trợ giá Exgo cho từng cung đường

  // e: Waiting Fee
  waitingFee := 0.0

  // f: Tip
  for n := 0; n < len(reqData.Tips); n++ {
    rs.TipFeeTotal += reqData.Tips[n].Fee
    rs.TipList = append(rs.TipList, res.Tip{
      TimeStr: reqData.Tips[n].Time,
      Fee:     reqData.Tips[n].Fee,
    })
  }

  rs.YouReceive = sumFareBreakdown + truckOperatorFee + rs.Surge + boost + waitingFee + rs.TipFeeTotal

  // 2. Shipper Pay -----------------------------------------------------------
  // Không cần tính. Lấy receipt của shipper gán vào

  // 3. Truck Owner Receive -----------------------------------------------------------
  rs.TruckOperator = res.TruckOperator{}
  rs.TruckOperator.Profit = cmMath.RoundTo((sumFareBreakdown+waitingFee)*pmSetting.TruckOperatorProfit, 2)
  rs.TruckOperator.Fee = cmMath.RoundTo(sumFareBreakdown*pmSetting.TruckOperatorFee, 2)
  rs.TruckOperator.Receive = rs.TruckOperator.Profit + rs.TruckOperator.Fee

  // 4. Exgo Receive -----------------------------------------------------------
  rs.Exgo = res.Exgo{}
  rs.Exgo.BookingFee = cmMath.RoundTo((sumFareBreakdown+waitingFee)*pmSetting.BookingFee, 2)
  rs.Exgo.Receive = rs.Exgo.BookingFee - boost

  // 5: VAT 01
  rs.VAT = shRc.VAT

  rs.Total = rs.YouReceive
  return
}

// createReceiptAndEstHistory will create receipt and estimation history in DB
func (bus *BUS) createEstHistory(c *cmContext.CustomContext, estInfo req.EstimateInfo, vhPaymentInfo model.PaymentSettingData) bool {
  // Parse EstimateInfo struct to JSON
  odInfo, err := json.Marshal(structs.Map(estInfo))
  if err != nil {
    log.ErrorCtx(c, err)
    return false
  }
  // Parse PaymentSetting struct to JSON
  paymentInfo, err := json.Marshal(structs.Map(vhPaymentInfo))
  if err != nil {
    log.ErrorCtx(c, err)
    return false
  }

  history := model.EstimationHistory{
    ID:                 cuid.New(),
    OrderID:            estInfo.OrderID,
    ShipperID:          estInfo.ShipperID,
    OrderInfo:          string(odInfo),
    PaymentSettingData: string(paymentInfo),
  }
  if !bus.Repo.CreateEstimationHistory(c, nil, history) {
    return false
  }
  return true
}
