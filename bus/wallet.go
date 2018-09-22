package bus

import (
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"github.com/lucsky/cuid"
	"net/http"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

// EstimateOrderPrice will return cost of order
// Create new receipt or update exist receipt of order if receipt was not locked
func (bus *BUS) CreateWallet(ctx context.Context, token modelSE.TokenInfo, info req.WalletInfo) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Get payment info by vehicle id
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
