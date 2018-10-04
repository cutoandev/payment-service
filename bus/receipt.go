package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmMath "bitbucket.org/exgo-microservices/exgo-common/math"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"encoding/json"
	"fmt"
	"github.com/fatih/structs"
	"github.com/lucsky/cuid"
	"net/http"
	"payment-service/config/lang"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

// CalculateBaseReceipt will return receipt fee without fee
func (bus *BUS) CalculateBaseReceipt(ctx context.Context, token modelSE.TokenInfo, reqData req.EstimateInfo) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Get payment info for shipper
	pmInfoShipper, getErr := bus.Repo.GetVehiclePaymentInfoByRole(ctx, reqData.VehicleID, cmEnum.ShipperRole)
	if pmInfoShipper == nil || getErr {
		return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_vehicle_payment_info", bus.Locale)
	}
	if !bus.createEstHistory(ctx, reqData, *pmInfoShipper) {
		return res.Message(http.StatusBadRequest, "res_msg.payment.estimate_fail", bus.Locale)
	}

	// Get payment info for driver
	pmInfoDriver, getErr := bus.Repo.GetVehiclePaymentInfoByRole(ctx, reqData.VehicleID, cmEnum.DriverRole)
	if pmInfoDriver == nil || getErr {
		return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_vehicle_payment_info", bus.Locale)
	}
	if !bus.createEstHistory(ctx, reqData, *pmInfoDriver) {
		return res.Message(http.StatusBadRequest, "res_msg.payment.estimate_fail", bus.Locale)
	}

	return res.Data(http.StatusOK, "res_msg.payment.estimate_success", bus.Locale,
		map[string]interface{}{
			"driver":  structs.Map(calculatePriceForBaseReceipt(reqData, *pmInfoDriver)),
			"shipper": structs.Map(calculatePriceForBaseReceipt(reqData, *pmInfoShipper)),
		},
	)
}

// CalculateExtraReceipt will return extra fee list
func (bus *BUS) CalculateExtraReceipt(ctx context.Context, token modelSE.TokenInfo, reqData req.EstimateInfo) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Get payment info for shipper
	pmInfoShipper, getErr := bus.Repo.GetVehiclePaymentInfoByRole(ctx, reqData.VehicleID, cmEnum.ShipperRole)
	if pmInfoShipper == nil || getErr {
		return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_vehicle_payment_info", bus.Locale)
	}
	if !bus.createEstHistory(ctx, reqData, *pmInfoShipper) {
		return res.Message(http.StatusBadRequest, "res_msg.payment.estimate_fail", bus.Locale)
	}

	// Get payment info for driver
	pmInfoDriver, getErr := bus.Repo.GetVehiclePaymentInfoByRole(ctx, reqData.VehicleID, cmEnum.DriverRole)
	if pmInfoDriver == nil || getErr {
		return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_vehicle_payment_info", bus.Locale)
	}
	if !bus.createEstHistory(ctx, reqData, *pmInfoDriver) {
		return res.Message(http.StatusBadRequest, "res_msg.payment.calculate_extra_fee_fail", bus.Locale)
	}

	return res.Data(http.StatusOK, "res_msg.payment.estimate_success", bus.Locale,
		map[string]interface{}{
			"driver":  structs.Map(bus.calculatePriceForExtraReceipt(reqData, *pmInfoDriver)),
			"shipper": structs.Map(bus.calculatePriceForExtraReceipt(reqData, *pmInfoShipper)),
		},
	)
}

// ------- Private Funcs -------

func calculatePriceForBaseReceipt(reqData req.EstimateInfo, pmInfo model.VehiclePaymentInfo) res.BaseReceipt {
	// 1: Fare Breakdown
	fareBreakdown := res.FareBreakdown{
		BaseFare: pmInfo.BaseFare, // C
		Distance: res.DistanceFee{
			Distance:  reqData.Distance,
			UnitPrice: pmInfo.UnitPrice,
			Fee:       RoundUp((reqData.Distance/1000)*pmInfo.UnitPrice, 2), // S x a
		},
		RouteFee: RoundUp(pmInfo.Velocity*(float64(reqData.ETA)/60)*pmInfo.UnitPrice-(reqData.Distance/1000)*pmInfo.UnitPrice, 2), // V x T x a  - DistanceFee
		StopFee:  RoundUp(float64(len(reqData.Schedules)-2)*pmInfo.StopFee, 2),                                                    // (O - 2) x Đơn phí theo mỗi loại
	}

	// 2: Surge
	// TODO: Missing Surge
	surge := 0.0
	subtotal := fareBreakdown.BaseFare + fareBreakdown.Distance.Fee + fareBreakdown.RouteFee + fareBreakdown.StopFee + surge

	// 3: VAT
	vat := 0.0
	switch pmInfo.UserRole {
	case cmEnum.ShipperRole.Int():
		vat = subtotal * 0.1
	}

	// 4: Tip
	moneyTips, tips := 0.0, []res.Tip{}
	for _, t := range reqData.Tips {
		moneyTips += t.Fee
		tips = append(tips, res.Tip{
			Time: t.Time,
			Fee:  t.Fee,
		})
	}

	return res.BaseReceipt{
		FareBreakdown: fareBreakdown,
		Surge:         RoundUp(surge, 2),
		VAT:           RoundUp(vat, 2),
		Tips:          tips,
		Total:         RoundUp(subtotal+vat+float64(moneyTips), 2),
	}
}

func (bus *BUS) calculatePriceForExtraReceipt(reqData req.EstimateInfo, pmInfo model.VehiclePaymentInfo) (rs res.ExtraReceipt) {
	// 1: Waiting fee
	waitingFeeTotal := 0.0
	// NOTE: reqData.Schedules must be sorted
	for n := 0; n < len(reqData.Schedules); n++ {
		fee := cmMath.RoundUp((reqData.Schedules[n].WaitingMinutes-pmInfo.MaxWaitingMinutes)*pmInfo.WaitingFee, 2)
		if fee < 0 {
			fee = 0
		}
		waitingFeeTotal += fee
		rs.WaitingFeeList = append(rs.WaitingFeeList, res.ExtraWaitingFee{
			ScheduleID: reqData.Schedules[n].ScheduleID,
			Minutes:    cmMath.RoundUp(reqData.Schedules[n].WaitingMinutes, 2),
			Fee:        fee,
			StatusStr: string(
				lang.I18n().T(
					bus.Locale,
					fmt.Sprintf("res_msg.schedule.waiting.%s", reqData.Schedules[n].StatusStr),
				),
			),
		})
	}
	rs.WaitingUnitPrice = pmInfo.WaitingFee
	rs.WaitingFeeTotal = waitingFeeTotal

	// 2: VAT
	rs.VAT = waitingFeeTotal * 10.0 / 100

	// 3: Tip
	moneyTips, tips := 0.0, []res.Tip{}
	for _, t := range reqData.Tips {
		moneyTips += t.Fee
		tips = append(tips, res.Tip{
			Time: t.Time,
			Fee:  t.Fee,
		})
	}
	rs.TipsFeeTotal = moneyTips

	// 4: Total
	rs.Total = RoundUp(rs.WaitingFeeTotal+rs.VAT+rs.TipsFeeTotal, 2)
	return
}

// createReceiptAndEstHistory will create receipt and estimation history in DB
func (bus *BUS) createEstHistory(ctx context.Context, estInfo req.EstimateInfo, vhPaymentInfo model.VehiclePaymentInfo) bool {
	// Parse EstimateInfo struct to JSON
	odInfo, err := json.Marshal(structs.Map(estInfo))
	if err != nil {
		log.Error(err)
		return false
	}
	// Parse VehiclePaymentInfo struct to JSON
	paymentInfo, err := json.Marshal(structs.Map(vhPaymentInfo))
	if err != nil {
		log.Error(err)
		return false
	}

	history := model.EstimationHistory{
		ID:                 cuid.New(),
		OrderID:            estInfo.OrderID,
		ShipperID:          estInfo.ShipperID,
		OrderInfo:          string(odInfo),
		VehiclePaymentInfo: string(paymentInfo),
	}
	if !bus.Repo.CreateEstimationHistory(ctx, nil, history) {
		return false
	}
	return true
}
