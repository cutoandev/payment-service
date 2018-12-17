package bus

import (
	cmContext "bitbucket.org/exgo-microservices/exgo-common/context"
	"bitbucket.org/exgo-microservices/exgo-common/lang"
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmMath "bitbucket.org/exgo-microservices/exgo-common/math"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"fmt"
	"github.com/fatih/structs"
	"net/http"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

// CalculateExtraReceipt will return extra fee list
func (bus *BUS) CalculateExtraReceipt(c cmContext.CustomContext, token modelSE.TokenInfo, reqData req.EstimateInfo) res.Response {
	ctx, cancel := cmContext.InitCtxFromCustomCtx(c)
	defer cancel()
	log.InfofCtx(c, "Calculate extra receipt for order id: %s. Request data: %+v", reqData.OrderID, reqData)

	// Get payment info for driver
	pmInfoDriver, getErr := bus.Repo.GetPaymentSettingDataByRole(ctx, reqData.VehicleID, cmEnum.DriverRole)
	if pmInfoDriver == nil || getErr {
		return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_payment_setting_data", c.GetLocale())
	}
	if !bus.createEstHistory(c, reqData, *pmInfoDriver) {
		return res.Message(http.StatusBadRequest, "res_msg.payment.calculate_extra_fee_fail", c.GetLocale())
	}

	return res.Data(http.StatusOK, "res_msg.payment.estimate_success", c.GetLocale(),
		map[string]interface{}{
			"driver":  structs.Map(bus.calculatePriceForExtraReceipt(c, reqData, *pmInfoDriver, cmEnum.DriverRole)),
			"shipper": structs.Map(bus.calculatePriceForExtraReceipt(c, reqData, *pmInfoDriver, cmEnum.ShipperRole)),
		},
	)
}

// ------- Private Funcs -------

func (bus *BUS) calculatePriceForExtraReceipt(c cmContext.CustomContext, reqData req.EstimateInfo, pmSetting model.PaymentSettingData, role cmEnum.UserRole) (exRc res.ExtraReceipt) {
	exRc.Version = pmSetting.Version
	BookingProfitFee := pmSetting.BookingFee + pmSetting.TruckOperatorProfit // % của Booking fee + Truck owner profit
	w := 0.0

	switch role {
	case cmEnum.DriverRole:
		w = pmSetting.WaitingFee
	case cmEnum.ShipperRole:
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
