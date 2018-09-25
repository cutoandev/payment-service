package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"net/http"
	"payment-service/config/lang"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/model/res"
)

// Send $ from Shipper's available balance wallet to Exgo's available balance wallet for holding
func (bus *BUS) ConfirmOrder(ctx context.Context, token modelSE.TokenInfo, info req.ConfirmOrder) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Get shipper's wallet to validate
	shWallet, errRs := bus.getWallet(ctx, info.ShipperID, cmEnum.ShipperRole)
	if errRs != nil {
		return *errRs
	}
	// Get EXGO's wallet to validate
	exgoWallet, errRs := bus.getWallet(ctx, EXGO_WALLET_ID, cmEnum.AdminRole)
	if errRs != nil {
		return *errRs
	}

	// Validate $ in shipper wallet
	if shWallet.AvailableBalance < info.Receipt.Total {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.shipper_available_balance_not_enough", bus.Locale)
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	// Subtract Total price from Shipper's AVAILABLE wallet
	params := UpdateMoneyForWalletParams{
		BalanceType:  enum.AvailableBalanceType,
		PayerWallet:  nil,
		PayeeWallet:  shWallet,
		ChangeValue:  -info.Receipt.Total,
		ExchangeType: enum.ConfirmOrderTransactionStatus.Int(),
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.subtract_total_from_shipper_description",
			map[string]interface{}{
				"order_id": info.OrderID,
			}),
		),
	}
	errRs = bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Add Total price to Exgo's AVAILABLE wallet
	params = UpdateMoneyForWalletParams{
		BalanceType:  enum.AvailableBalanceType,
		PayerWallet:  shWallet,
		PayeeWallet:  exgoWallet,
		ChangeValue:  info.Receipt.Total,
		ExchangeType: enum.ConfirmOrderTransactionStatus.Int(),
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

	// Get driver's wallet to validate
	drWallet, errRs := bus.getWallet(ctx, info.DriverID, cmEnum.DriverRole)
	if errRs != nil {
		return *errRs
	}
	// Get EXGO's wallet to validate
	exgoWallet, errRs := bus.getWallet(ctx, EXGO_WALLET_ID, cmEnum.AdminRole)
	if errRs != nil {
		return *errRs
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	// Subtract BookingFee for Driver from Exgo's AVAILABLE wallet
	params := UpdateMoneyForWalletParams{
		BalanceType:  enum.AvailableBalanceType,
		PayerWallet:  nil, // Special case when EXGO send $ to another wallet
		PayeeWallet:  exgoWallet,
		ChangeValue:  -info.Receipt.BookingFee,
		ExchangeType: enum.CompleteOrderTransactionStatus.Int(),
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.subtract_bookingfee_from_exgo_description",
			map[string]interface{}{
				"order_id": info.OrderID,
			}),
		),
	}
	errRs = bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Add rest $ of order to Exgo's LEDGER wallet after send BookingFee to Driver
	params = UpdateMoneyForWalletParams{
		BalanceType:  enum.LedgerBalanceType,
		PayerWallet:  nil, // Special case when EXGO send $ to another wallet
		PayeeWallet:  exgoWallet,
		ChangeValue:  round(info.Receipt.Total - info.Receipt.BookingFee),
		ExchangeType: enum.CompleteOrderTransactionStatus.Int(),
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
		BalanceType:  enum.BothBalanceType,
		PayerWallet:  exgoWallet,
		PayeeWallet:  drWallet,
		ChangeValue:  info.Receipt.BookingFee,
		ExchangeType: enum.CompleteOrderTransactionStatus.Int(),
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
