package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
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

func (bus *BUS) EstimateOrderPrice(ctx context.Context, token modelSE.TokenInfo, reqData req.EstimateInfo) res.Response {
	paymentInfo, getErr := bus.Repo.GetPaymentInfoByID(ctx, reqData.VehicleID)
	if getErr {
		return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_vehicle_payment_info", bus.Locale)
	}

	// ----- Fare Breakdown -----
	fareBreakdown := res.FareBreakdown{
		BaseFare: paymentInfo.BaseFare, // C
		Distance: res.DistanceFee{
			Distance:  round(reqData.Distance / 1000),
			UnitPrice: paymentInfo.UnitPrice,
			Fee:       round((reqData.Distance / 1000) * paymentInfo.UnitPrice), // S x a
		},
		RouteFee: round(0.75*(float64(reqData.Time)/60)*paymentInfo.UnitPrice - (reqData.Distance/1000)*paymentInfo.UnitPrice), // V x T x a  - DistanceFee
		StopFee:  round(float64(len(reqData.Schedules)-2) * paymentInfo.StopFee),                                               // (O - 2) x Đơn phí theo mỗi loại
		Surge:    0,                                                                                                            // Tăng giá biến động cung cầu.
	}
	fareTotal := fareBreakdown.BaseFare + fareBreakdown.Distance.Fee + fareBreakdown.RouteFee + fareBreakdown.StopFee + fareBreakdown.Surge

	// ----- Service fee -----
	serviceFee := res.ServiceFee{
		TruckOwerFee: round((fareTotal / 0.95) * 0.05), // Fare total/(1-5%) x 5%
		BookingFee:   round((fareTotal / 0.9) * 0.1),   // Fare total/(1-10%) x 10%
		Promotion:    0,                                // - code value
	}
	subTotal := fareTotal + serviceFee.TruckOwerFee + serviceFee.BookingFee - serviceFee.Promotion

	vat := round(subTotal * 0.1) // subTotal x 10%

	moneyTips, tips := 0, []res.Tip{}
	for _, t := range reqData.Tips {
		moneyTips += t.Fee
		tips = append(tips, res.Tip{
			Time: t.Time,
			Fee:  t.Fee,
		})
	}

	tipsStr, _ := json.Marshal(map[string]interface{}{"tips": tips})
	rc := model.Receipt{
		ID:        cuid.New(),
		OrderID:   reqData.OrderID,
		ShipperID: reqData.ShipperID,
		BaseFare:  paymentInfo.BaseFare,

		Distance:          fareBreakdown.Distance.Distance,
		DistanceUnitPrice: fareBreakdown.Distance.UnitPrice,
		DistanceFee:       fareBreakdown.Distance.Fee,

		RouteFee: fareBreakdown.RouteFee,
		StopFee:  fareBreakdown.StopFee,
		Surge:    fareBreakdown.Surge,

		WaitingMinutes:   nil,
		WaitingUnitPrice: paymentInfo.WaitingFee,
		WaitingFee:       nil,

		TruckOwerFee: serviceFee.TruckOwerFee,
		BookingFee:   serviceFee.BookingFee,
		Promotion:    serviceFee.Promotion,
		SubTotal:     subTotal,

		VAT:   vat,
		Tips:  string(tipsStr),
		Total: subTotal + vat + float64(moneyTips),
	}

	if !bus.createReceiptAndEstHistory(ctx, rc, reqData, *paymentInfo) {
		return res.Message(http.StatusBadRequest, "res_msg.payment.estimate_fail", bus.Locale)
	}

	return res.Data(http.StatusOK, "res_msg.payment.estimate_success",
		structs.Map(res.Receipt{
			ID:            rc.ID,
			FareBreakdown: fareBreakdown,
			ServiceFee:    serviceFee,
			SubTotal:      rc.SubTotal,
			VAT:           rc.VAT,
			Tips:          tips,
			Total:         rc.Total,
		}),
		bus.Locale)
}

// createReceiptAndEstHistory will create receipt and estimation history in DB
func (bus *BUS) createReceiptAndEstHistory(ctx context.Context, rc model.Receipt, estInfo req.EstimateInfo, vhPaymentInfo model.VehiclePaymentInfo) bool {
	// Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	if !bus.Repo.CreateReceipt(ctx, tx, rc) {
		return false
	}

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
		OrderID:            rc.OrderID,
		ShipperID:          rc.ShipperID,
		OrderInfo:          string(odInfo),
		VehiclePaymentInfo: string(paymentInfo),
	}
	if !bus.Repo.CreateEstimationHistory(ctx, tx, history) {
		return false
	}

	// Stop transaction
	err = tx.Commit()
	if err != nil {
		log.Error(err)
		return false
	}
	return true
}
