package bus

import (
	cmContext "bitbucket.org/exgo-microservices/exgo-common/context"
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmMath "bitbucket.org/exgo-microservices/exgo-common/math"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"encoding/json"
	"github.com/fatih/structs"
	"github.com/labstack/echo"
	"github.com/lucsky/cuid"
	"net/http"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

// CalculateBaseReceipt will return receipt fee without fee
func (bus *BUS) CalculateBaseReceipt(c echo.Context, token modelSE.TokenInfo, reqData req.EstimateInfo) res.Response {
	ctx, cancel := cmContext.InitCtx(c, bus.CtxTimeout)
	defer cancel()
	log.InfofCtx(ctx, "Calculate base receipt for order id: %s. Request data: %+v", reqData.OrderID, reqData)

	// Get payment info for driver
	pmInfoDriver, getErr := bus.Repo.GetPaymentSettingDataByRole(ctx, reqData.VehicleID, cmEnum.DriverRole)
	if pmInfoDriver == nil || getErr {
		return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_payment_setting_data", bus.Locale)
	}
	if !bus.createEstHistory(ctx, reqData, *pmInfoDriver) {
		return res.Message(http.StatusBadRequest, "res_msg.payment.estimate_fail", bus.Locale)
	}

	shRc := bus.calculateBaseReceiptForShipper(reqData, *pmInfoDriver)
	return res.Data(http.StatusOK, "res_msg.payment.estimate_success", bus.Locale,
		map[string]interface{}{
			"shipper": structs.Map(shRc),
			"driver":  structs.Map(bus.calculateBaseReceiptForDriver(reqData, *pmInfoDriver, shRc)),
		},
	)
}

// ------- Private Funcs -------

func (bus *BUS) calculateBaseReceiptForShipper(reqData req.EstimateInfo, pmSetting model.PaymentSettingData) (rs res.BaseReceipt) {
	rs.Version = pmSetting.Version
	BookingProfitFee := pmSetting.BookingFee + pmSetting.TruckOperatorProfit // % của Booking fee + Truck owner profit
	C := pmSetting.BaseFare + pmSetting.BaseFare*BookingProfitFee            // C'
	a := pmSetting.UnitPrice + pmSetting.UnitPrice*BookingProfitFee          // a'
	O := pmSetting.StopFee + pmSetting.StopFee*BookingProfitFee              // O'
	Y := 0.0                                                                 // Phần trăm tăng giá khi cầu vượt cung (chưa làm)

	// 1: Fare Breakdown
	fareBreakdown := res.FareBreakdown{}
	fareBreakdown.BaseFare = cmMath.RoundUp(C, 2) // C'
	fareBreakdown.Distance = res.DistanceFee{
		Distance:  reqData.Distance,
		UnitPrice: a,                                              // a'
		Fee:       cmMath.RoundUp((reqData.Distance/1000.0)*a, 2), // S*a'
	}
	fareBreakdown.RouteFee = cmMath.RoundUp(pmSetting.Velocity*(float64(reqData.ETA)/60)*a-fareBreakdown.Distance.Fee, 2) // V*T*a' - DistanceFee
	fareBreakdown.StopFee = cmMath.RoundUp(float64(len(reqData.Schedules)-2)*O, 2)                                        // (D-2)*O'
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
	rs.VAT = cmMath.RoundUp(subtotal*pmSetting.VAT, 2)

	rs.Total = cmMath.RoundUp(subtotal+rs.VAT, 2)
	return
}

func (bus *BUS) calculateBaseReceiptForDriver(reqData req.EstimateInfo, pmSetting model.PaymentSettingData, shRc res.BaseReceipt) (rs res.BaseReceipt) {
	rs.Version = pmSetting.Version
	C := pmSetting.BaseFare  // C
	a := pmSetting.UnitPrice // a
	O := pmSetting.StopFee   // O

	// 1. You Receive-----------------------------------------------------------
	// a: Fare Breakdown
	fareBreakdown := res.FareBreakdown{}
	fareBreakdown.BaseFare = C // C
	fareBreakdown.Distance = res.DistanceFee{
		Distance:  reqData.Distance,
		UnitPrice: a,                                              // a
		Fee:       cmMath.RoundUp((reqData.Distance/1000.0)*a, 2), // S*a
	}
	fareBreakdown.RouteFee = cmMath.RoundUp(pmSetting.Velocity*(float64(reqData.ETA)/60)*a-fareBreakdown.Distance.Fee, 2) // V*T*a - DistanceFee
	fareBreakdown.StopFee = cmMath.RoundUp(float64(len(reqData.Schedules)-2)*O, 2)                                        // (D-2)*O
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
	rs.TruckOperator.Profit = cmMath.RoundUp((sumFareBreakdown+waitingFee)*pmSetting.TruckOperatorProfit, 2)
	rs.TruckOperator.Fee = cmMath.RoundUp(sumFareBreakdown*pmSetting.TruckOperatorFee, 2)
	rs.TruckOperator.Receive = rs.TruckOperator.Profit + rs.TruckOperator.Fee

	// 4. Exgo Receive -----------------------------------------------------------
	rs.Exgo = res.Exgo{}
	rs.Exgo.BookingFee = cmMath.RoundUp((sumFareBreakdown+waitingFee)*pmSetting.BookingFee, 2)
	rs.Exgo.Receive = rs.Exgo.BookingFee - boost

	// 5: VAT 01
	rs.VAT = shRc.VAT

	rs.Total = rs.YouReceive
	return
}

// createReceiptAndEstHistory will create receipt and estimation history in DB
func (bus *BUS) createEstHistory(ctx context.Context, estInfo req.EstimateInfo, vhPaymentInfo model.PaymentSettingData) bool {
	// Parse EstimateInfo struct to JSON
	odInfo, err := json.Marshal(structs.Map(estInfo))
	if err != nil {
		log.ErrorCtx(ctx, err)
		return false
	}
	// Parse PaymentSettingData struct to JSON
	paymentInfo, err := json.Marshal(structs.Map(vhPaymentInfo))
	if err != nil {
		log.ErrorCtx(ctx, err)
		return false
	}

	history := model.EstimationHistory{
		ID:                 cuid.New(),
		OrderID:            estInfo.OrderID,
		ShipperID:          estInfo.ShipperID,
		OrderInfo:          string(odInfo),
		PaymentSettingData: string(paymentInfo),
	}
	if !bus.Repo.CreateEstimationHistory(ctx, nil, history) {
		return false
	}
	return true
}
