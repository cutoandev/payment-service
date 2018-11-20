package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/lang"
	cmMath "bitbucket.org/exgo-microservices/exgo-common/math"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"fmt"
	"github.com/fatih/structs"
	"net/http"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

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
