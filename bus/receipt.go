package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"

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

func (bus *BUS) LockReceipt(ctx context.Context, token modelSE.TokenInfo, rcID string) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Checking existed receipt is locked or not
	rc, getErr := bus.Repo.GetReceiptByID(ctx, rcID)
	if getErr {
		return res.Message(http.StatusInternalServerError, "res_msg.has_error", bus.Locale)
	}
	if rc == nil {
		return res.Message(http.StatusNotFound, "res_msg.receipt.not_found", bus.Locale)
	}
	if rc.ShipperID != token.UserID {
		return res.Message(http.StatusUnauthorized, "res_msg.receipt.not_found", bus.Locale)
	}
	if rc.Status == enum.LockedReceipt.Int() {
		return res.Message(http.StatusForbidden, "res_msg.receipt.already_locked", bus.Locale)
	}

	// Update status of receipt to LOCKED
	if !bus.Repo.LockReceipt(ctx, nil, rc.ID) {
		return res.Message(http.StatusBadRequest, "res_msg.receipt.lock_fail", bus.Locale)
	}
	return res.Message(http.StatusAccepted, "res_msg.receipt.lock_success", bus.Locale)
}

// createReceiptAndEstHistory will create receipt and estimation history in DB
func (bus *BUS) createReceiptAndEstHistory(ctx context.Context, existRC *model.Receipt, newRC model.Receipt, estInfo req.EstimateInfo, vhPaymentInfo model.VehiclePaymentInfo) bool {
	// Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	// Not remove receipt when order already exist and status is Locked
	if existRC != nil && existRC.Status != enum.LockedReceipt.Int() && !bus.Repo.RemoveReceiptByOrderID(ctx, tx, existRC.OrderID) ||
		!bus.Repo.CreateReceipt(ctx, tx, newRC) {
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
		OrderID:            newRC.OrderID,
		ShipperID:          newRC.ShipperID,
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
