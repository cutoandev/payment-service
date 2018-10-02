package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"encoding/json"
	"github.com/fatih/structs"
	"github.com/lucsky/cuid"
	"net/http"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

// EstimateOrderPrice will return cost of order
// Create new receipt or update exist receipt of order if receipt was not locked
func (bus *BUS) EstimateOrderPrice(ctx context.Context, token modelSE.TokenInfo, reqData req.EstimateInfo) res.Response {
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
			"driver":  structs.Map(calculatePrice(reqData, *pmInfoDriver)),
			"shipper": structs.Map(calculatePrice(reqData, *pmInfoShipper)),
		},
	)
}

// ------- Private Funcs -------

func calculatePrice(reqData req.EstimateInfo, pmInfo model.VehiclePaymentInfo) res.Receipt {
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
	moneyTips, tips := 0, []res.Tip{}
	for _, t := range reqData.Tips {
		moneyTips += t.Fee
		tips = append(tips, res.Tip{
			Time: t.Time,
			Fee:  t.Fee,
		})
	}

	return res.Receipt{
		FareBreakdown: fareBreakdown,
		Surge:         RoundUp(surge, 2),
		VAT:           RoundUp(vat, 2),
		Tips:          tips,
		Total:         RoundUp(subtotal+vat+float64(moneyTips), 2),
	}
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
