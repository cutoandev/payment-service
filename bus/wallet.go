package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"github.com/lucsky/cuid"
	"net/http"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

// CreateWallet will create wallet for user
func (bus *BUS) CreateWallet(ctx context.Context, token modelSE.TokenInfo, info req.WalletInfo) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Get exist wallet to validate
	exWallet, getErr := bus.Repo.GetWalletByUserID(ctx, info.UserID)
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

	// Get exist wallet to validate
	exWallet, getErr := bus.Repo.GetWalletByUserID(ctx, info.UserID)
	if getErr {
		return res.Message(http.StatusBadRequest, "res_msg.has_error", bus.Locale)
	}
	if exWallet == nil {
		return res.Message(http.StatusForbidden, "res_msg.wallet.not_found", bus.Locale)
	}

	// Add money to wallet
	exWallet.AvailableBalance += float64(info.Money)
	exWallet.LedgerBalance += float64(info.Money)

	// Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	tsHistory := model.TransactionHistory{
		ID:               cuid.New(),
		WalletID:         exWallet.ID,
		AvailableBalance: exWallet.AvailableBalance,
		LedgerBalance:    exWallet.LedgerBalance,
		ChangeValue:      info.Money,
		ExchangeType:     enum.TopupTransactionStatus.Int(),
		Description:      info.Description,
		Payer:            `{"payer":""`,
		Payee:            `{"payee":""`,
		Documents:        nil,
	}
	if !bus.Repo.CreateTransactionHistory(ctx, tx, tsHistory) {
		if err := tx.Rollback(); err != nil {
			log.Error("Rollback UpdateFirstCheckTime() of order fail!", err)
		}
		return res.Message(http.StatusBadRequest, "res_msg.wallet.topup_fail", bus.Locale)
	}

	if !bus.Repo.UpdateMoneyForWallet(ctx, tx, *exWallet) {
		if err := tx.Rollback(); err != nil {
			log.Error("Rollback UpdateFirstCheckTime() of order fail!", err)
		}
		return res.Message(http.StatusBadRequest, "res_msg.wallet.topup_fail", bus.Locale)
	}

	// Stop transaction
	err := tx.Commit()
	if err != nil {
		log.Error(err)
		return res.Message(http.StatusBadRequest, "res_msg.wallet.topup_fail", bus.Locale)
	}

	return res.Message(http.StatusOK, "res_msg.wallet.topup_success", bus.Locale)
}
