package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/lang"
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmMath "bitbucket.org/exgo-microservices/exgo-common/math"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"encoding/json"
	"github.com/fatih/structs"
	"github.com/jinzhu/copier"
	"github.com/jmoiron/sqlx"
	"github.com/lucsky/cuid"
	"net/http"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

type (
	UpdateMoneyForWalletParams struct {
		BalanceType      enum.BalanceType
		PayerWallet      *model.Wallet
		PayeeWallet      *model.Wallet
		ShipperID        *string
		DriverID         *string
		OrderID          *string
		OrderPaymentType *string
		ReceiptID        *string
		ChangeValue      float64
		TransactionType  string
		Description      string
		Documents        []string
		RequestInfo      string
	}
)

// CreateWallet will create wallet for user
func (bus *BUS) CreateWallet(ctx context.Context, token modelSE.TokenInfo, info req.WalletInfo) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	// Get exist wallet to validate
	exWallet, getErr := bus.Repo.GetWalletByUser(ctx, info.UserID, cmEnum.GetUserRoleEnum(info.UserRole).Str())
	if getErr {
		return res.Message(http.StatusBadRequest, "res_msg.has_error", bus.Locale)
	}
	if exWallet != nil {
		return res.Message(http.StatusOK, "res_msg.wallet.already_existed", bus.Locale)
	}

	newWallet := model.Wallet{
		ID:       cuid.New(),
		UserID:   info.UserID,
		UserRole: cmEnum.GetUserRoleEnum(info.UserRole).Str(),
		Status:   enum.ActiveWallet.Str(),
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
	tokenStr := ParseTokenToStr(token)

	// Init payer's wallet info. Here is CS
	payerWallet := &model.Wallet{
		UserID:   token.UserID,
		UserName: token.Name,
		UserRole: cmEnum.GetUserRoleEnum(token.GetRole()).Str(),
	}

	// Get exist payee wallet to validate
	payeeWallet, errRs := bus.getWallet(ctx, info.UserID, cmEnum.GetUserRoleEnum(info.UserRole))
	if errRs != nil {
		return *errRs
	}

	// Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	params := UpdateMoneyForWalletParams{
		BalanceType:     enum.BothBalanceType,
		PayerWallet:     payerWallet,
		PayeeWallet:     payeeWallet,
		ChangeValue:     info.Money,
		TransactionType: enum.TopupTransactionStatus.Str(),
		RequestInfo:     tokenStr,
		Description:     info.Description,
		Documents:       info.Documents,
	}

	switch cmEnum.GetUserRoleEnum(info.UserRole) {
	case cmEnum.DriverRole:
		params.DriverID = &info.UserID
	case cmEnum.ShipperRole:
		params.ShipperID = &info.UserID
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

// GetWalletInfo will return wallet info of user
func (bus *BUS) GetWalletInfo(ctx context.Context, token modelSE.TokenInfo, usID string, role cmEnum.UserRole) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()

	usWallet, errRs := bus.getWallet(ctx, usID, role)
	if errRs != nil {
		return *errRs
	}
	wlRs := &res.Wallet{}
	copier.Copy(wlRs, usWallet)
	return res.Data(http.StatusOK, "res_msg.wallet.get_info_success", bus.Locale, structs.Map(wlRs))
}

// ------- Private Funcs -------

func (bus *BUS) getWallet(ctx context.Context, userID string, role cmEnum.UserRole) (wl *model.Wallet, errRes *res.Response) {
	// Get exist wallet to validate
	exWallet, getErr := bus.Repo.GetWalletByUser(ctx, userID, role.Str())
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
	exWallet.AvailableBalance = cmMath.Round(exWallet.AvailableBalance)
	exWallet.LedgerBalance = cmMath.Round(exWallet.LedgerBalance)
	return exWallet, nil
}

func (bus *BUS) updateMoneyInWallet(ctx context.Context, tx *sqlx.Tx, info UpdateMoneyForWalletParams) (errRes *res.Response) {
	tempTsHistory := model.TransactionHistory{
		ID:              cuid.New(),
		ShipperID:       info.ShipperID,
		DriverID:        info.DriverID,
		OrderID:         info.OrderID,
		ReceiptID:       info.ReceiptID,
		ChangeValue:     info.ChangeValue,
		TransactionType: info.TransactionType,
		Description:     info.Description,
		Documents:       ParseDocumentsToStr(info.Documents),
		RequestInfo:     info.RequestInfo,
	}

	// Ví thanh toán
	payerInfo, _ := json.Marshal(
		model.InternalPayer{},
	)
	if info.PayerWallet != nil {
		payerInfo, _ = json.Marshal(
			model.InternalPayer{
				Info: &model.InternalPayerInfo{
					UserID:   info.PayerWallet.UserID,
					UserName: info.PayerWallet.UserName,
					Role:     info.PayerWallet.UserRole,
				},
			},
		)
	}
	tempTsHistory.Payer = string(payerInfo)

	// Ví thụ hưởng
	payeeInfo, _ := json.Marshal(
		model.InternalPayee{},
	)
	if info.PayeeWallet != nil {
		payeeInfo, _ = json.Marshal(
			model.InternalPayee{
				Info: &model.InternalPayeeInfo{
					UserID:   info.PayeeWallet.UserID,
					UserName: info.PayeeWallet.UserName,
					Role:     info.PayeeWallet.UserRole,
				},
			},
		)
		tempTsHistory.WalletID = &info.PayeeWallet.ID
		tempTsHistory.AvailableBalance = info.PayeeWallet.AvailableBalance
		tempTsHistory.LedgerBalance = info.PayeeWallet.LedgerBalance
	}
	tempTsHistory.Payee = string(payeeInfo)

	switch info.BalanceType {
	case enum.BothBalanceType:
		tempTsHistory.AvailableBalance += info.ChangeValue
		tempTsHistory.LedgerBalance += info.ChangeValue
	case enum.AvailableBalanceType:
		tempTsHistory.AvailableBalance += info.ChangeValue
	case enum.LedgerBalanceType:
		tempTsHistory.LedgerBalance += info.ChangeValue
	}
	// Set payment type + Balance for creating transaction
	if info.OrderPaymentType != nil {
		paymentType := ""
		switch cmEnum.GetPaymentTypeEnum(*info.OrderPaymentType) {
		case cmEnum.CashPaymentType:
			paymentType = cmEnum.CashPaymentType.Str()
		case cmEnum.TopupPaymentType:
			paymentType = cmEnum.TopupPaymentType.Str()
		case cmEnum.UnknownPaymentType:
			paymentType = cmEnum.UnknownPaymentType.Str()
		}
		if len(paymentType) > 0 {
			tempTsHistory.PaymentType = &paymentType
		}
	}

	if !bus.Repo.CreateTransactionHistory(ctx, tx, tempTsHistory) {
		if err := tx.Rollback(); err != nil {
			log.Error("Rollback CreateTransactionHistory()! Error:", err)
		}
		return &res.Response{
			Status:  http.StatusBadRequest,
			Message: string(lang.I18n().T(bus.Locale, "res_msg.transaction.create_fail")),
		}
	}

	// Not subtract order fee to wallet of shipper if order payment type is CASH
	if cmEnum.GetPaymentTypeEnum(*info.OrderPaymentType) == cmEnum.CashPaymentType {
		return nil
	}

	if !bus.Repo.UpdateBalanceWallet(ctx, tx, *info.PayeeWallet, info.ChangeValue, info.BalanceType) {
		if err := tx.Rollback(); err != nil {
			log.Error("Rollback UpdateBalanceWallet()! Error:", err)
		}
		return &res.Response{
			Status:  http.StatusBadRequest,
			Message: string(lang.I18n().T(bus.Locale, "res_msg.wallet.change_balance_fail")),
		}
	}
	return nil
}
