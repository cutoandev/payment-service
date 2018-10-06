package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmMath "bitbucket.org/exgo-microservices/exgo-common/math"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"net/http"
	"payment-service/bus/service"
	"payment-service/config/lang"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/model/res"
	svModel "payment-service/model/service"
	"payment-service/repository/model"
	"sync"
)

// Send $ from Shipper's available balance wallet to Exgo's available balance wallet for holding
func (bus *BUS) ConfirmReceipt(ctx context.Context, token modelSE.TokenInfo, info req.ConfirmReceipt) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()
	tokenStr := ParseTokenToStr(token)

	// CheckOwner
	if token.IsShipper() && token.UserID != info.ShipperID {
		return res.Message(http.StatusUnauthorized, "res_msg.receipt.not_owner", bus.Locale)
	}
	// Check Order already confirmed or not
	ts, _ := bus.Repo.GetTranHistoryByReceiptIDAndTranType(ctx, info.ReceiptID, enum.ConfirmReceiptTransactionStatus)
	if ts != nil {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.already_confirm_receipt", bus.Locale)
	}

	wg := new(sync.WaitGroup)
	shWallet, exWallet, rc := &model.Wallet{}, &model.Wallet{}, &svModel.Receipt{}
	errShWallet, errExWallet := &res.Response{}, &res.Response{}

	wg.Add(3)
	// Get shipper's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		shWallet, errShWallet = bus.getWallet(ctx, info.ShipperID, cmEnum.ShipperRole)
	}(wg)

	// Get EXGO's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		exWallet, errExWallet = bus.getWallet(ctx, ExgoWalletID, cmEnum.AdminRole)
	}(wg)

	// Call service to get receipt
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		rc = service.GetReceiptByID(bus.Token, info.ReceiptID)
	}(wg)
	wg.Wait()

	if errShWallet != nil {
		return *errShWallet
	}
	if errExWallet != nil {
		return *errExWallet
	}
	if rc == nil {
		return res.Message(http.StatusBadRequest, "res_msg.receipt.not_found", bus.Locale)
	}

	// Validate $ in shipper wallet
	if shWallet.AvailableBalance < rc.Data.Total {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.shipper_available_balance_not_enough", bus.Locale)
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	// Subtract Total price from Shipper's AVAILABLE wallet
	params := UpdateMoneyForWalletParams{
		ShipperID:       &info.ShipperID,
		OrderID:         &info.OrderID,
		ReceiptID:       &info.ReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     &SysWallet,
		PayeeWallet:     shWallet,
		ChangeValue:     -rc.Data.Total,
		TransactionType: enum.ConfirmReceiptTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.subtract_total_from_shipper_description",
			map[string]interface{}{
				"order_id": info.OrderID,
			}),
		),
	}
	errRs := bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Add Total price to Exgo's AVAILABLE wallet
	params = UpdateMoneyForWalletParams{
		OrderID:         &info.OrderID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     shWallet,
		PayeeWallet:     exWallet,
		ChangeValue:     rc.Data.Total,
		TransactionType: enum.ConfirmReceiptTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.add_total_to_exgo_description",
			map[string]interface{}{
				"order_id": info.OrderID,
			}),
		),
	}
	errRs = bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// --- Stop transaction
	err := tx.Commit()
	if err != nil {
		log.Error(err)
		return res.Message(http.StatusBadRequest, "res_msg.transaction.confirm_order_fail", bus.Locale)
	}

	return res.Message(http.StatusOK, "res_msg.transaction.confirm_order_success", bus.Locale)
}

// CompleteOrder will handle for complete order
func (bus *BUS) CompleteOrder(ctx context.Context, token modelSE.TokenInfo, info req.CompleteOrder) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()
	tokenStr := ParseTokenToStr(token)

	// CheckOwner
	if token.IsDriver() && token.UserID != info.DriverID {
		return res.Message(http.StatusUnauthorized, "res_msg.receipt.not_owner", bus.Locale)
	}
	// Check transaction history to see $ already change from shipper, driver's wallet
	ts, _ := bus.Repo.GetTranHistoryByReceiptIDAndTranType(ctx, info.DriverID, enum.CompleteOrderTransactionStatus)
	if ts != nil {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.already_complete_order_for_driver_wallet", bus.Locale)
	}

	wg := new(sync.WaitGroup)
	drWallet, exWallet, drRC := &model.Wallet{}, &model.Wallet{}, &svModel.Receipt{}
	errDrWallet, errExWallet := &res.Response{}, &res.Response{}

	wg.Add(3)
	// Get driver's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		drWallet, errDrWallet = bus.getWallet(ctx, info.DriverID, cmEnum.DriverRole)
	}(wg)

	// Get EXGO's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		exWallet, errExWallet = bus.getWallet(ctx, ExgoWalletID, cmEnum.AdminRole)
	}(wg)

	// Call service to get Driver's receipt
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		drRC = service.GetReceiptByID(bus.Token, info.DriverReceiptID)
	}(wg)
	wg.Wait()

	if errDrWallet != nil {
		return *errDrWallet
	}
	if errExWallet != nil {
		return *errExWallet
	}
	if drRC == nil || drRC.Data.Total == 0 {
		return res.Message(http.StatusBadRequest, "res_msg.receipt.not_found", bus.Locale)
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	driverReceive := cmMath.RoundUp(drRC.Data.BaseFare+
		drRC.Data.DistanceFee+
		drRC.Data.RouteFee+
		drRC.Data.StopFee+
		drRC.Data.Surge+
		drRC.Data.WaitingFee+
		drRC.Data.TipFeeTotal, 2)
	// Subtract DriverReceive for Driver from Exgo's AVAILABLE wallet
	params := UpdateMoneyForWalletParams{
		ShipperID:       &info.ShipperID,
		DriverID:        &info.DriverID,
		OrderID:         &info.OrderID,
		ReceiptID:       &info.DriverReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     &SysWallet, // Special case when EXGO send $ to another wallet
		PayeeWallet:     exWallet,
		ChangeValue:     -driverReceive,
		TransactionType: enum.CompleteOrderTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.temp_subtract_from_exgo_description",
			map[string]interface{}{
				"order_id": info.OrderID,
			}),
		),
	}
	errRs := bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Add DriverReceive to Driver's AVAILABLE wallet
	params = UpdateMoneyForWalletParams{
		ShipperID:       &info.ShipperID,
		DriverID:        &info.DriverID,
		OrderID:         &info.OrderID,
		ReceiptID:       &info.DriverReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     exWallet,
		PayeeWallet:     drWallet,
		ChangeValue:     driverReceive,
		TransactionType: enum.CompleteOrderTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.add_total_to_driver_description",
			map[string]interface{}{
				"order_id": info.OrderID,
			}),
		),
	}
	errRs = bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// --- Stop transaction
	err := tx.Commit()
	if err != nil {
		log.Error(err)
		return res.Message(http.StatusBadRequest, "res_msg.transaction.complete_order_fail", bus.Locale)
	}

	return res.Message(http.StatusOK, "res_msg.transaction.complete_order_success", bus.Locale)
}
