package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"encoding/json"
	"github.com/jmoiron/sqlx"
	"github.com/lucsky/cuid"
	"net/http"
	"payment-service/config/lang"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

type (
	UpdateMoneyForWalletParams struct {
		BalanceType  enum.BalanceType
		PayerWallet  *model.Wallet
		PayeeWallet  *model.Wallet
		ChangeValue  float64
		ExchangeType int
		Description  string
		Documents    []string
	}
)

// CreateWallet will create wallet for user
func (bus *BUS) CreateWallet(ctx context.Context, token modelSE.TokenInfo, info req.WalletInfo) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Get exist wallet to validate
	exWallet, getErr := bus.Repo.GetWalletByUserID(ctx, info.UserID, info.UserRole)
	if getErr {
		return res.Message(http.StatusBadRequest, "res_msg.has_error", bus.Locale)
	}
	if exWallet != nil {
		return res.Message(http.StatusForbidden, "res_msg.wallet.already_existed", bus.Locale)
	}

	newWallet := model.Wallet{
		ID:       cuid.New(),
		UserID:   info.UserID,
		UserRole: info.UserRole,
		Status:   enum.ActiveWallet.Int(),
	}
	if !bus.Repo.CreateWallet(ctx, nil, newWallet) {
		return res.Message(http.StatusBadRequest, "res_msg.wallet.create_fail", bus.Locale)
	}

	return res.Message(http.StatusOK, "res_msg.wallet.create_success", bus.Locale)
}

// TopupWallet will topup wallet for user
func (bus *BUS) TopupWallet(ctx context.Context, token modelSE.TokenInfo, info req.TopupInfo) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Init payer's wallet info. Here is CS
	payerWallet := &model.Wallet{
		UserID:   info.UserID,
		UserRole: info.UserRole,
	}

	// Get exist payee wallet to validate
	payeeWallet, errRs := bus.getWallet(ctx, info.UserID, cmEnum.GetUserRoleEnumByInt(info.UserRole))
	if errRs != nil {
		return *errRs
	}

	// Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	params := UpdateMoneyForWalletParams{
		BalanceType:  enum.BothBalanceType,
		PayerWallet:  payerWallet,
		PayeeWallet:  payeeWallet,
		ChangeValue:  info.Money,
		ExchangeType: enum.TopupTransactionStatus.Int(),
		Description:  info.Description,
	}
	errRs = bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Stop transaction
	err := tx.Commit()
	if err != nil {
		log.Error(err)
		return res.Message(http.StatusBadRequest, "res_msg.wallet.topup_fail", bus.Locale)
	}

	return res.Message(http.StatusOK, "res_msg.wallet.topup_success", bus.Locale)
}

// CompleteOrder will handle for complete order
func (bus *BUS) CompleteOrder(ctx context.Context, token modelSE.TokenInfo, info req.CompleteOrder) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Get shipper's wallet to validate
	exgoWallet, errRs := bus.getWallet(ctx, EXGO_WALLET_ID, cmEnum.AdminRole)
	if errRs != nil {
		return *errRs
	}
	// Get driver's wallet to validate
	drWallet, errRs := bus.getWallet(ctx, info.DriverID, cmEnum.DriverRole)
	if errRs != nil {
		return *errRs
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	description := string(lang.I18n().T(
		bus.Locale,
		"res_msg.transaction.complete_order_description",
		map[string]interface{}{
			"order_id": info.OrderID,
		}))

	// Subtract BookingFee for Driver from Exgo's AVAILABLE wallet
	params := UpdateMoneyForWalletParams{
		BalanceType:  enum.AvailableBalanceType,
		PayerWallet:  nil, // Special case when EXGO send $ to another wallet
		PayeeWallet:  exgoWallet,
		ChangeValue:  -info.Receipt.BookingFee,
		Description:  description,
		ExchangeType: enum.CompleteOrderTransactionStatus.Int(),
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
		Description:  description,
		ExchangeType: enum.CompleteOrderTransactionStatus.Int(),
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
		Description:  description,
		ExchangeType: enum.CompleteOrderTransactionStatus.Int(),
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

// ------- Private Funcs -------

func (bus *BUS) getWallet(ctx context.Context, userID string, role cmEnum.UserRole) (wl *model.Wallet, errRes *res.Response) {
	// Get exist wallet to validate
	exWallet, getErr := bus.Repo.GetWalletByUserID(ctx, userID, role.Int())
	if getErr {
		return nil,
			&res.Response{
				Status:  http.StatusBadRequest,
				Message: string(lang.I18n().T(bus.Locale, "res_msg.has_error")),
			}
	}
	if exWallet == nil {
		msg := string(lang.I18n().T(bus.Locale, "res_msg.wallet.not_found"))
		switch role {
		case cmEnum.DriverRole:
			msg = string(lang.I18n().T(bus.Locale, "res_msg.wallet.not_found_for_driver"))
		case cmEnum.ShipperRole:
			msg = string(lang.I18n().T(bus.Locale, "res_msg.wallet.not_found_for_shipper"))
		}
		return exWallet, &res.Response{Status: http.StatusForbidden, Message: msg}
	}
	return exWallet, nil
}

func (bus *BUS) updateMoneyInWallet(ctx context.Context, tx *sqlx.Tx, info UpdateMoneyForWalletParams) (errRes *res.Response) {
	payerInfo, _ := json.Marshal(
		model.InternalPayer{},
	)
	if info.PayerWallet != nil {
		payerInfo, _ = json.Marshal(
			model.InternalPayer{
				Info: model.InternalPayerInfo{
					UserID: info.PayerWallet.UserID,
					Role:   info.PayerWallet.UserRole,
				},
			},
		)
	}

	payeeInfo, _ := json.Marshal(
		model.InternalPayee{
			Info: model.InternalPayeeInfo{
				UserID: info.PayeeWallet.UserID,
				Role:   info.PayeeWallet.UserRole,
			},
		},
	)
	tempTsHistory := model.TransactionHistory{
		ID:               cuid.New(),
		WalletID:         info.PayeeWallet.ID,
		AvailableBalance: info.PayeeWallet.AvailableBalance + info.ChangeValue,
		LedgerBalance:    info.PayeeWallet.LedgerBalance + info.ChangeValue,
		ChangeValue:      info.ChangeValue,
		ExchangeType:     info.ExchangeType,
		Description:      info.Description,
		Payer:            string(payerInfo),
		Payee:            string(payeeInfo),
		Documents:        info.Documents,
	}
	if !bus.Repo.CreateTransactionHistory(ctx, tx, tempTsHistory) {
		if err := tx.Rollback(); err != nil {
			log.Error("Rollback CreateTransactionHistory()! Error:", err)
		}
		return &res.Response{
			Status:  http.StatusBadRequest,
			Message: string(lang.I18n().T(bus.Locale, "res_msg.wallet.topup_fail")),
		}
	}

	if !bus.Repo.UpdateBalanceWallet(ctx, tx, *info.PayeeWallet, info.ChangeValue, info.BalanceType) {
		if err := tx.Rollback(); err != nil {
			log.Error("Rollback UpdateBalanceWallet()! Error:", err)
		}
		return &res.Response{
			Status:  http.StatusBadRequest,
			Message: string(lang.I18n().T(bus.Locale, "res_msg.wallet.topup_fail")),
		}
	}

	return nil
}
