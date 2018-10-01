package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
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
		exWallet, errExWallet = bus.getWallet(ctx, EXGO_WALLET_ID, cmEnum.AdminRole)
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
		ReceiptID:       &info.ReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     nil,
		PayeeWallet:     shWallet,
		ChangeValue:     -rc.Data.Total,
		TransactionType: enum.ConfirmReceiptTransactionStatus.Int(),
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
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     shWallet,
		PayeeWallet:     exWallet,
		ChangeValue:     rc.Data.Total,
		TransactionType: enum.ConfirmReceiptTransactionStatus.Int(),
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

	// CheckOwner
	if token.IsDriver() && token.UserID != info.DriverID {
		return res.Message(http.StatusUnauthorized, "res_msg.receipt.not_owner", bus.Locale)
	}
	// Check Order already confirmed or not
	ts, _ := bus.Repo.GetTranHistoryByReceiptIDAndTranType(ctx, info.ReceiptID, enum.CompleteOrderTransactionStatus)
	if ts != nil {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.already_complete_order", bus.Locale)
	}

	wg := new(sync.WaitGroup)
	drWallet, exWallet, rc := &model.Wallet{}, &model.Wallet{}, &svModel.Receipt{}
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
		exWallet, errExWallet = bus.getWallet(ctx, EXGO_WALLET_ID, cmEnum.AdminRole)
	}(wg)

	// Call service to get receipt
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		rc = service.GetReceiptByID(bus.Token, info.ReceiptID)
	}(wg)
	wg.Wait()

	if errDrWallet != nil {
		return *errDrWallet
	}
	if errExWallet != nil {
		return *errExWallet
	}
	if rc == nil || rc.Data.Total == 0 || rc.Data.BookingFee == 0 {
		return res.Message(http.StatusBadRequest, "res_msg.receipt.not_found", bus.Locale)
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	// Subtract BookingFee for Driver from Exgo's AVAILABLE wallet
	params := UpdateMoneyForWalletParams{
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     nil, // Special case when EXGO send $ to another wallet
		PayeeWallet:     exWallet,
		ChangeValue:     -rc.Data.BookingFee,
		TransactionType: enum.CompleteOrderTransactionStatus.Int(),
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.subtract_bookingfee_from_exgo_description",
			map[string]interface{}{
				"order_id": info.OrderID,
			}),
		),
	}
	errRs := bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Add rest $ of order to Exgo's LEDGER wallet after send BookingFee to Driver
	params = UpdateMoneyForWalletParams{
		BalanceType:     enum.LedgerBalanceType,
		PayerWallet:     nil, // Special case when EXGO send $ to another wallet
		PayeeWallet:     exWallet,
		ChangeValue:     RoundUp(rc.Data.Total-rc.Data.BookingFee, 2),
		TransactionType: enum.CompleteOrderTransactionStatus.Int(),
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.ledger_balance.add_profits_to_exgo_description",
			map[string]interface{}{
				"order_id": info.OrderID,
			}),
		),
	}
	errRs = bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Add BookingFee to Driver's wallet
	params = UpdateMoneyForWalletParams{
		BalanceType:     enum.BothBalanceType,
		PayerWallet:     exWallet,
		PayeeWallet:     drWallet,
		ChangeValue:     rc.Data.BookingFee,
		TransactionType: enum.CompleteOrderTransactionStatus.Int(),
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.both_balance.add_bookingfee_from_exgo_description",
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
