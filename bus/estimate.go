package bus

import (
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"github.com/fatih/structs"
	"net/http"
	"payment-service/model/req"
	"payment-service/model/res"
)

func (bus *BUS) EstimateOrderPrice(ctx context.Context, token modelSE.TokenInfo, info req.EstimateInfo) res.Response {
	paymentInfo, getErr := bus.Repo.GetPaymentInfoByID(ctx, info.VehicleID)
	if getErr {
		return res.Message(http.StatusBadRequest, "res_msg.payment.estimate_fail", bus.Locale)
	}

	// ----- Fare Breakdown -----
	fareBreakdown := res.FareBreakdown{
		BaseFare: paymentInfo.BaseFare, // C
		Distance: res.DistanceFee{
			Distance:  round(info.Distance / 1000),
			UnitPrice: paymentInfo.UnitPrice,
			Fee:       round((info.Distance / 1000) * paymentInfo.UnitPrice), // S x a
		},
		RouteFee: round(0.75*(float64(info.Time)/60)*paymentInfo.UnitPrice - (info.Distance/1000)*paymentInfo.UnitPrice), // V x T x a  - DistanceFee
		StopFee:  round(float64(len(info.Schedules)-2) * paymentInfo.StopFee),                                            // (O - 2) x Đơn phí theo mỗi loại
		Surge:    0,                                                                                                      // Tăng giá biến động cung cầu.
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
	for _, t := range info.Tips {
		moneyTips += t.Fee
		tips = append(tips, res.Tip{
			Note: t.Note,
			Fee:  t.Fee,
		})
	}

	return res.Data(http.StatusOK, "res_msg.payment.estimate_success",
		structs.Map(res.Receipt{
			FareBreakdown: fareBreakdown,
			ServiceFee:    serviceFee,
			SubTotal:      subTotal,
			VAT:           vat,
			Tips:          tips,
			Total:         subTotal + vat + float64(moneyTips),
		}),
		bus.Locale)
}
