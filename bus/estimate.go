package bus

import (
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"math"

	"context"
	"encoding/json"
	"github.com/fatih/structs"
	"github.com/lucsky/cuid"
	"net/http"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

// EstimateOrderPrice will return cost of order
// Create new receipt or update exist receipt of order if receipt was not locked
func (bus *BUS) EstimateOrderPrice(ctx context.Context, token modelSE.TokenInfo, reqData req.EstimateInfo) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Checking exist receipt was locked or not
	existRC, getErr := bus.Repo.GetReceiptByOrderID(ctx, reqData.OrderID)
	if getErr {
		return res.Message(http.StatusInternalServerError, "res_msg.has_error", bus.Locale)
	}
	if existRC != nil && existRC.Status == enum.LockedReceipt.Int() {
		return res.Message(http.StatusForbidden, "res_msg.payment.already_estimated", bus.Locale)
	}

	// Get payment info by vehicle id
	paymentInfo, getErr := bus.Repo.GetPaymentInfoByID(ctx, reqData.VehicleID)
	if paymentInfo == nil || getErr {
		return res.Message(http.StatusBadRequest, "res_msg.payment.not_found_vehicle_payment_info", bus.Locale)
	}

	// ----- Fare Breakdown -----
	fareBreakdown := res.FareBreakdown{
		BaseFare: paymentInfo.BaseFare, // C
		Distance: res.DistanceFee{
			Distance:  round(reqData.Distance / 1000),
			UnitPrice: paymentInfo.UnitPrice,
			Fee:       math.Round((reqData.Distance / 1000) * paymentInfo.UnitPrice), // S x a
		},
		RouteFee: math.Round(0.75*(float64(reqData.ETA)/60)*paymentInfo.UnitPrice - (reqData.Distance/1000)*paymentInfo.UnitPrice), // V x T x a  - DistanceFee
		StopFee:  math.Round(float64(len(reqData.Schedules)-2) * paymentInfo.StopFee),                                              // (O - 2) x Đơn phí theo mỗi loại
		Surge:    0,                                                                                                                // Tăng giá biến động cung cầu.
	}
	fareTotal := fareBreakdown.BaseFare + fareBreakdown.Distance.Fee + fareBreakdown.RouteFee + fareBreakdown.StopFee + fareBreakdown.Surge

	// ----- Service fee -----
	serviceFee := res.ServiceFee{
		TruckOwerFee: math.Round((fareTotal / 0.95) * 0.05), // Fare total/(1-5%) x 5%
		BookingFee:   math.Round((fareTotal / 0.9) * 0.1),   // Fare total/(1-10%) x 10%
		Promotion:    0,                                     // - code value
	}
	subTotal := fareTotal + serviceFee.TruckOwerFee + serviceFee.BookingFee - serviceFee.Promotion

	vat := math.Round(subTotal * 0.1) // subTotal x 10%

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
		Status:    enum.OpeningReceipt.Int(),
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
		Total: math.Round(subTotal + vat + float64(moneyTips)),
	}

	if !bus.createReceiptAndEstHistory(ctx, existRC, rc, reqData, *paymentInfo) {
		return res.Message(http.StatusBadRequest, "res_msg.payment.estimate_fail", bus.Locale)
	}

	return res.Data(http.StatusOK, "res_msg.payment.estimate_success",
		structs.Map(res.Receipt{
			ReceiptID:     rc.ID,
			FareBreakdown: fareBreakdown,
			ServiceFee:    serviceFee,
			SubTotal:      rc.SubTotal,
			VAT:           rc.VAT,
			Tips:          tips,
			Total:         rc.Total,
		}),
		bus.Locale)
}
