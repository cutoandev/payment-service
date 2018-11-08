package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/lang"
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
			"driver":  structs.Map(bus.calculatePriceForBaseReceipt(reqData, *pmInfoDriver, cmEnum.DriverRole)),
			"shipper": structs.Map(bus.calculatePriceForBaseReceipt(reqData, *pmInfoShipper, cmEnum.ShipperRole)),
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

func (bus *BUS) calculatePriceForBaseReceipt(reqData req.EstimateInfo, pmInfo model.VehiclePaymentInfo, role cmEnum.UserRole) (rs res.BaseReceipt) {
	// 1: Fare Breakdown
	fareBreakdown := res.FareBreakdown{
		BaseFare: pmInfo.BaseFare, // C
		Distance: res.DistanceFee{
			Distance:  reqData.Distance,
			UnitPrice: pmInfo.UnitPrice,
			Fee:       cmMath.RoundUp((reqData.Distance/1000.0)*pmInfo.UnitPrice, 2), // S x a
		},
		RouteFee: cmMath.RoundUp(pmInfo.Velocity*(float64(reqData.ETA)/60)*pmInfo.UnitPrice-(reqData.Distance/1000)*pmInfo.UnitPrice, 2), // V x T x a  - DistanceFee
		StopFee:  cmMath.RoundUp(float64(len(reqData.Schedules)-2)*pmInfo.StopFee, 2),                                                    // (O - 2) x Đơn phí theo mỗi loại
	}
	rs.FareBreakdown = fareBreakdown
	// 2: Surge
	// TODO: Missing Surge
	rs.Surge = 0.0
	subtotal := fareBreakdown.BaseFare + fareBreakdown.Distance.Fee + fareBreakdown.RouteFee + fareBreakdown.StopFee + rs.Surge

	// 3: VAT
	switch cmEnum.GetUserRoleEnum(pmInfo.UserRole) {
	case cmEnum.ShipperRole:
		rs.VAT = subtotal * 0.1
	}

	// 4: Tip
	for n := 0; n < len(reqData.Tips); n++ {
		rs.TipFeeTotal += reqData.Tips[n].Fee
		rs.TipList = append(rs.TipList, res.Tip{
			TimeStr: reqData.Tips[n].Time,
			Fee:     reqData.Tips[n].Fee,
		})
	}
	rs.Total = cmMath.RoundUp(subtotal+rs.VAT+rs.TipFeeTotal, 2)

	// Only estimate for driver
	if role == cmEnum.DriverRole {
		rs.YouReceive = cmMath.RoundUp(fareBreakdown.BaseFare+
			fareBreakdown.Distance.Fee+
			fareBreakdown.RouteFee+
			fareBreakdown.StopFee+
			rs.Surge+
			rs.TipFeeTotal, 2)
		rs.TruckOwnerReceive = cmMath.RoundUp((fareBreakdown.BaseFare+
			fareBreakdown.Distance.Fee+
			fareBreakdown.RouteFee+
			fareBreakdown.StopFee+
			rs.Surge)*5.0/100, 2)
		rs.ServiceFee = cmMath.RoundUp((fareBreakdown.BaseFare+
			fareBreakdown.Distance.Fee+
			fareBreakdown.RouteFee+
			fareBreakdown.StopFee+
			rs.Surge)*10.0/100, 2)
		rs.ExgoReceive += rs.ServiceFee
	}
	return
}

func (bus *BUS) calculatePriceForExtraReceipt(reqData req.EstimateInfo, pmInfo model.VehiclePaymentInfo) (exRc res.ExtraReceipt) {
	// 1: Waiting fee
	waitingFeeTotal := 0.0
	// NOTE: reqData.Schedules must be sorted
	for n := 0; n < len(reqData.Schedules); n++ {
		fee := cmMath.RoundUp((reqData.Schedules[n].WaitingMinutes-pmInfo.MaxWaitingMinutes)*pmInfo.WaitingFee, 2)
		if fee < 0 {
			fee = 0.0
		}
		waitingFeeTotal += fee
		exRc.WaitingFeeList = append(exRc.WaitingFeeList, res.ExtraWaitingFee{
			ScheduleID: reqData.Schedules[n].ScheduleID,
			Minutes:    cmMath.RoundUp(reqData.Schedules[n].WaitingMinutes, 2),
			Fee:        fee,
			StatusText: string(
				lang.I18n().T(
					bus.Locale,
					fmt.Sprintf("res_msg.schedule.waiting.%s", reqData.Schedules[n].Status),
				),
			),
		})
	}
	exRc.MaxWaitingMinutes = pmInfo.MaxWaitingMinutes
	exRc.WaitingUnitPrice = pmInfo.WaitingFee
	exRc.WaitingFeeTotal = waitingFeeTotal

	// 2: VAT
	exRc.VAT = waitingFeeTotal * 10.0 / 100

	// 3: Tip
	for n := 0; n < len(reqData.Tips); n++ {
		exRc.TipFeeTotal += reqData.Tips[n].Fee
		exRc.TipList = append(exRc.TipList, res.Tip{
			TimeStr: reqData.Tips[n].Time,
			Fee:     reqData.Tips[n].Fee,
		})
	}

	// 4: Other fee
	for n := 0; n < len(reqData.OtherFees); n++ {
		exRc.OtherFeeTotal += reqData.OtherFees[n].Fee
		exRc.OtherFeeList = append(exRc.OtherFeeList, res.ExtraOtherFee{
			Type:     reqData.OtherFees[n].Type,
			Name:     reqData.OtherFees[n].Name,
			Fee:      reqData.OtherFees[n].Fee,
			Note:     reqData.OtherFees[n].Note,
			FilesURL: reqData.OtherFees[n].FilesURL,
			TimeStr:  reqData.OtherFees[n].TimeStr,
		})
	}

	// 5: Total
	exRc.Total = cmMath.RoundUp(exRc.WaitingFeeTotal+exRc.VAT+exRc.TipFeeTotal+exRc.OtherFeeTotal, 2)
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
