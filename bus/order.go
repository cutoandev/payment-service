package bus

import (
	cmContext "bitbucket.org/exgo-microservices/exgo-common/context"
	"bitbucket.org/exgo-microservices/exgo-common/lang"
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmMath "bitbucket.org/exgo-microservices/exgo-common/math"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"github.com/jmoiron/sqlx"
	"net/http"
	"os"
	"payment-service/bus/service"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/model/res"
	svModel "payment-service/model/service"
	"payment-service/repository/model"
	"payment-service/util"
	"strconv"
	"sync"
	"time"
)

type (
	ParamsForHandleExtraFeeWhenCompleted struct {
		TokenStr      string
		ReqInfo       req.CompleteOrder
		ShipperRc     svModel.Receipt
		DriverRc      svModel.Receipt
		ShipperWallet model.Wallet
		DriverWallet  model.Wallet
		ExgoWallet    model.Wallet
	}

	ParamsForHandleCanceledOrder struct {
		TokenStr string
		ReqInfo  req.CancelOrder
		Wallets  Wallets
	}
)

// Send $ from Shipper's available balance wallet to Exgo's available balance wallet for holding
func (bus *BUS) ConfirmReceipt(c cmContext.CustomContext, info req.ConfirmReceipt) res.Response {
	log.InfofCtx(c, "Confirm receipt for order id: %s. Request data: %+v", info.Order.ID, info)

	// CheckOwner
	if c.TokenInfo.IsShipper() && c.TokenInfo.UserID != info.Order.ShipperID {
		return res.Message(http.StatusUnauthorized, "res_msg.receipt.not_owner", c.GetLocale())
	}
	// Check Order already confirmed or not
	ts, _ := bus.Repo.GetTranHistoryByReceiptIDAndTranType(c, info.ReceiptID, enum.ConfirmReceiptTransactionStatus)
	if ts != nil {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.already_confirm_receipt", c.GetLocale())
	}

	wg := new(sync.WaitGroup)
	shWallet, exWallet, rc := &model.Wallet{}, &model.Wallet{}, &svModel.Receipt{}
	errShWallet, errExWallet := &res.Response{}, &res.Response{}

	wg.Add(3)
	// Get shipper's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		shWallet, errShWallet = bus.getWallet(c, info.Order.ShipperID, cmEnum.ShipperRole)
	}(wg)

	// Get EXGO's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		exWallet, errExWallet = bus.getWallet(c, ExgoWalletID, cmEnum.AdminRole)
	}(wg)

	// Call service to get receipt
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		rc = service.GetReceiptByID(c, info.ReceiptID)
	}(wg)
	wg.Wait()

	if errShWallet != nil {
		return *errShWallet
	}
	if errExWallet != nil {
		return *errExWallet
	}
	if rc == nil {
		return res.Message(http.StatusBadRequest, "res_msg.receipt.not_found", c.GetLocale())
	}

	// Validate $ in shipper wallet
	if cmEnum.GetPaymentTypeEnum(info.Order.PaymentType) != cmEnum.CashPaymentType && shWallet.AvailableBalance < rc.Data.Total {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.shipper_available_balance_not_enough", c.GetLocale())
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	if cmEnum.TopupPaymentType == cmEnum.GetPaymentTypeEnum(info.Order.PaymentType) {
		// Subtract Total price from Shipper's AVAILABLE wallet
		params := UpdateMoneyForWalletParams{
			Order:           info.Order,
			ReceiptID:       &info.ReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet,
			PayeeWallet:     shWallet,
			ChangeValue:     -rc.Data.Total,
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description:     string(lang.I18n().T(c.GetLocale(), "res_msg.transaction.available_balance.sys_subtract_total_from_shipper_description")),
		}
		errRs := bus.updateMoneyInWallet(c, tx, params)
		if errRs != nil {
			return *errRs
		}

		// Add Total price to Exgo's AVAILABLE wallet
		params = UpdateMoneyForWalletParams{
			Order:           info.Order,
			ReceiptID:       &info.ReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     shWallet,
			PayeeWallet:     exWallet,
			ChangeValue:     rc.Data.Total,
			TransactionType: enum.ConfirmReceiptTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description:     string(lang.I18n().T(c.GetLocale(), "res_msg.transaction.available_balance.add_total_from_shipper_to_exgo_description")),
		}
		errRs = bus.updateMoneyInWallet(c, tx, params)
		if errRs != nil {
			return *errRs
		}
	} else if cmEnum.CashPaymentType == cmEnum.GetPaymentTypeEnum(info.Order.PaymentType) {
		// Transaction ghi nhận thông shipper đã đồng ý cho receipt này dạng cash
		// Không cần có: BalanceType, PayerWallet
		params := UpdateMoneyForWalletParams{
			Order:            info.Order,
			ReceiptID:        &info.ReceiptID,
			PayeeWallet:      shWallet,
			ChangeValue:      -rc.Data.Total,
			TransactionType:  enum.ConfirmReceiptTransactionStatus.Str(),
			RequestInfo:      ParseTokenToStr(c.GetTokenInfo()),
			NotUpdateBalance: true,
			Description:      string(lang.I18n().T(c.GetLocale(), "res_msg.transaction.cash.shipper_confirm_receipt")),
		}
		errRs := bus.updateMoneyInWallet(c, tx, params)
		if errRs != nil {
			return *errRs
		}
	}

	// --- Stop transaction
	err := tx.Commit()
	if err != nil {
		log.ErrorCtx(c, err)
		return res.Message(http.StatusBadRequest, "res_msg.transaction.confirm_order_fail", c.GetLocale())
	}
	return res.Message(http.StatusOK, "res_msg.transaction.confirm_order_success", c.GetLocale())
}

// Send $ back from Exgo's available balance wallet back to shipper's available balance wallet for holding
func (bus *BUS) CancelOrder(c cmContext.CustomContext, info req.CancelOrder) res.Response {
	log.InfofCtx(c, "Cancel order id: %s. Request data: %+v", info.Order.ID, info)

	// CheckOwner
	if c.TokenInfo.IsShipper() && c.TokenInfo.UserID != info.Order.ShipperID ||
		c.TokenInfo.IsDriver() && c.TokenInfo.UserID != info.Order.DriverID ||
		(c.TokenInfo.IsTruckOperator() && c.TokenInfo.UserID != info.Order.TruckOperatorID) {
		return res.Message(http.StatusUnauthorized, "res_msg.cancel.not_allow", c.GetLocale())
	}

	wg := new(sync.WaitGroup)
	drWallet, shWallet, toWallet, exWallet, shipperRc := &model.Wallet{}, &model.Wallet{}, &model.Wallet{}, &model.Wallet{}, &svModel.Receipt{}
	errDrWallet, errShWallet, errToWallet, errExWallet := &res.Response{}, &res.Response{}, &res.Response{}, &res.Response{}

	// Get driver's wallet to validate
	if len(info.Order.DriverID) > 0 {
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			if info.Order.DriverID != "" {
				drWallet, errDrWallet = bus.getWallet(c, info.Order.DriverID, cmEnum.DriverRole)
			}
		}(wg)
	}
	// Get shipper's wallet to validate
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		shWallet, errShWallet = bus.getWallet(c, info.Order.ShipperID, cmEnum.ShipperRole)
	}(wg)
	// Get truck operator's wallet to validate
	if len(info.Order.TruckOperatorID) > 0 {
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			toWallet, errToWallet = bus.getWallet(c, info.Order.TruckOperatorID, cmEnum.TruckOperatorRole)
		}(wg)
	}
	// Get EXGO's wallet to validate
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		exWallet, errExWallet = bus.getWallet(c, ExgoWalletID, cmEnum.AdminRole)
	}(wg)
	// Call service to get receipt
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		shipperRc = service.GetReceiptByID(c, info.ShipperReceiptID)
	}(wg)
	wg.Wait()

	if info.Order.DriverID != "" && errDrWallet != nil {
		return *errDrWallet
	}
	if errShWallet != nil {
		return *errShWallet
	}
	if errExWallet != nil {
		return *errExWallet
	}
	if info.Order.TruckOperatorID != "" && errToWallet != nil {
		return *errToWallet
	}
	if shipperRc == nil {
		return res.Message(http.StatusBadRequest, "res_msg.receipt.not_found", c.GetLocale())
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	// Nếu Order là dạng đã trừ tiền trong ví (Topup) thì phải hoàn tiền lại
	if cmEnum.TopupPaymentType == cmEnum.GetPaymentTypeEnum(info.Order.PaymentType) {
		// Tạm trừ tiền tổng của hóa đơn từ ví khả dụng của EXGO để chuyển vào ví của SHIPPER
		params := UpdateMoneyForWalletParams{
			Order:           info.Order,
			ReceiptID:       &info.ShipperReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet,
			PayeeWallet:     exWallet,
			ChangeValue:     -shipperRc.Data.Total,
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(c, tx, params)
		if errRs != nil {
			return *errRs
		}

		// Trả lại tiền tổng của hóa đơn vào ví khả dụng của SHIPPER
		params = UpdateMoneyForWalletParams{
			Order:           info.Order,
			ReceiptID:       &info.ShipperReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     exWallet,
			PayeeWallet:     shWallet,
			ChangeValue:     shipperRc.Data.Total,
			TransactionType: enum.CancelOrderTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.exgo_add_total_to_shipper_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, params)
		if errRs != nil {
			return *errRs
		}
	}

	// Phí phạt cho Shipper và Driver
	if util.CanGetFineFee(cmEnum.GetOrderStatusEnum(info.Order.Status)) {
		rsErr := bus.addFineFeeToWallet(c, tx, ParamsForHandleCanceledOrder{
			TokenStr: c.GetTokenStr(),
			ReqInfo:  info,
			Wallets: Wallets{
				ShipperWallet:       shWallet,
				DriverWallet:        drWallet,
				TruckOperatorWallet: toWallet,
				ExgoWallet:          exWallet,
			},
		})
		if rsErr != nil {
			return *rsErr
		}
	}

	// --- Stop transaction
	err := tx.Commit()
	if err != nil {
		log.ErrorCtx(c, err)
		return res.Message(http.StatusBadRequest, "res_msg.transaction.cancel_order_fail", c.GetLocale())
	}
	return res.Message(http.StatusOK, "res_msg.transaction.cancel_order_success", c.GetLocale())
}

// CompleteOrder will handle for complete order
func (bus *BUS) CompleteOrder(c cmContext.CustomContext, info req.CompleteOrder) res.Response {
	log.InfofCtx(c, "Complete order id: %s. Request data: %+v", info.Order.ID, info)

	// CheckOwner
	if c.TokenInfo.IsDriver() && c.TokenInfo.UserID != info.Order.DriverID {
		return res.Message(http.StatusUnauthorized, "res_msg.receipt.not_owner", c.GetLocale())
	}
	// Check transaction history to see $ already change from shipper, driver's wallet
	ts, _ := bus.Repo.GetTranHistoryByReceiptIDAndTranType(c, info.Order.DriverID, enum.CompleteOrderTransactionStatus)
	if ts != nil {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.already_complete_order_for_driver_wallet", c.GetLocale())
	}

	wg := new(sync.WaitGroup)
	drWallet, shWallet, exWallet, drRc, shRc := &model.Wallet{}, &model.Wallet{}, &model.Wallet{}, &svModel.Receipt{}, &svModel.Receipt{}
	errDrWallet, errShWallet, errExWallet := &res.Response{}, &res.Response{}, &res.Response{}

	wg.Add(5)
	// Get driver's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		drWallet, errDrWallet = bus.getWallet(c, info.Order.DriverID, cmEnum.DriverRole)
	}(wg)

	// Get shipper's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		shWallet, errShWallet = bus.getWallet(c, info.Order.ShipperID, cmEnum.ShipperRole)
	}(wg)

	// Get EXGO's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		exWallet, errExWallet = bus.getWallet(c, ExgoWalletID, cmEnum.AdminRole)
	}(wg)

	// Call service to get Driver's receipt
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		drRc = service.GetReceiptByID(c, info.DriverReceiptID)
	}(wg)

	// Call service to get Shipper's receipt
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		shRc = service.GetReceiptByID(c, info.ShipperReceiptID)
	}(wg)
	wg.Wait()

	if errDrWallet != nil {
		return *errDrWallet
	}
	if errShWallet != nil {
		return *errShWallet
	}
	if errExWallet != nil {
		return *errExWallet
	}
	if drRc == nil || drRc.Data.Total == 0 || shRc == nil || shRc.Data.Total == 0 {
		return res.Message(http.StatusBadRequest, "res_msg.receipt.not_found", c.GetLocale())
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	// Nếu Order là dạng đã trừ tiền trong ví (Topup) thì phải chuyển tiền cho Ví Driver
	if cmEnum.TopupPaymentType == cmEnum.GetPaymentTypeEnum(info.Order.PaymentType) {
		// Hệ thống tạm trừ tổng giá trị đã estimate của đơn hàng từ tài khoản khả dụng của exgo để chuyển cho tài xế
		params := UpdateMoneyForWalletParams{
			Order:           info.Order,
			ReceiptID:       &info.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet, // Special case when EXGO send $ to another wallet
			PayeeWallet:     exWallet,
			ChangeValue:     -drRc.Data.Total,
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(c, tx, params)
		if errRs != nil {
			return *errRs
		}

		// Chuyển số tiền hệ thống đang tạm giữ phía trên vào tài khoản khả dụng của tài xế
		params = UpdateMoneyForWalletParams{
			Order:           info.Order,
			ReceiptID:       &info.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     exWallet,
			PayeeWallet:     drWallet,
			ChangeValue:     drRc.Data.Total,
			TransactionType: enum.CompleteOrderTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.exgo_add_total_to_driver_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, params)
		if errRs != nil {
			return *errRs
		}

		paramsForExtraFee := ParamsForHandleExtraFeeWhenCompleted{
			TokenStr:      c.GetTokenStr(),
			ReqInfo:       info,
			DriverRc:      *drRc,
			ShipperRc:     *shRc,
			DriverWallet:  *drWallet,
			ShipperWallet: *shWallet,
			ExgoWallet:    *exWallet,
		}

		// Calculate extra some total
		paramsForExtraFee.DriverRc.Data.ExTipFeeTotal = drRc.ExTipFeeTotal()
		paramsForExtraFee.DriverRc.Data.ExWaitingFeeTotal = drRc.ExWaitingFeeTotal()
		paramsForExtraFee.DriverRc.Data.ExOtherFeeTotal = drRc.ExOtherFeeTotal()

		paramsForExtraFee.ShipperRc.Data.ExTipFeeTotal = shRc.ExTipFeeTotal()
		paramsForExtraFee.ShipperRc.Data.ExWaitingFeeTotal = shRc.ExWaitingFeeTotal()
		paramsForExtraFee.ShipperRc.Data.ExOtherFeeTotal = shRc.ExOtherFeeTotal()

		// Handle bus for TotalFeeTip
		errRs = bus.tipFeeTotalWhenCompleted(c, tx, paramsForExtraFee)
		if errRs != nil {
			return *errRs
		}

		// Handle bus for WaitingFeeTotal
		errRs = bus.waitingFeeTotalWhenCompleted(c, tx, paramsForExtraFee)
		if errRs != nil {
			return *errRs
		}

		// Handle bus for OtherFeeTotal
		errRs = bus.otherFeeTotalWhenCompleted(c, tx, paramsForExtraFee)
		if errRs != nil {
			return *errRs
		}
	} else if cmEnum.CashPaymentType == cmEnum.GetPaymentTypeEnum(info.Order.PaymentType) {
		// Transaction ghi nhận thông driver đã bấm hoàn thành order
		// Không cần có: BalanceType, PayerWallet, PayeeWallet
		params := UpdateMoneyForWalletParams{
			Order:            info.Order,
			ReceiptID:        &info.DriverReceiptID,
			PayeeWallet:      drWallet,
			ChangeValue:      drRc.Data.Total,
			TransactionType:  enum.CompleteOrderTransactionStatus.Str(),
			RequestInfo:      ParseTokenToStr(c.GetTokenInfo()),
			NotUpdateBalance: true,
			Description:      string(lang.I18n().T(c.GetLocale(), "res_msg.transaction.cash.driver_complete_order")),
		}
		errRs := bus.updateMoneyInWallet(c, tx, params)
		if errRs != nil {
			return *errRs
		}
	}

	// --- Stop transaction
	err := tx.Commit()
	if err != nil {
		log.ErrorCtx(c, err)
		return res.Message(http.StatusBadRequest, "res_msg.transaction.complete_order_fail", c.GetLocale())
	}
	return res.Message(http.StatusOK, "res_msg.transaction.complete_order_success", c.GetLocale())
}

// ------- Private Funcs -------

func (bus *BUS) tipFeeTotalWhenCompleted(c cmContext.CustomContext, tx *sqlx.Tx, params ParamsForHandleExtraFeeWhenCompleted) *res.Response {
	// Trừ tổng tiền boa phát sinh thêm phải trả mà shipper thêm vào sau khi xác nhận đơn hàng
	if params.ShipperRc.Data.ExTipFeeTotal > 0 {
		// Hệ thống tạm trừ tổng tiền boa phát sinh thêm vào ví khả dụng của shipper
		// Để chuyển sang cho ví khả dụng của EXGO
		paramsTemp := UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet,
			PayeeWallet:     &params.ShipperWallet,
			ChangeValue:     -params.ShipperRc.Data.ExTipFeeTotal,
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_ex_tip_fee_total_from_shipper_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền boa phát sinh thêm được tạm giữ phía trên sang cho ví khả dụng của EXGO
		paramsTemp = UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ShipperWallet,
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     params.ShipperRc.Data.ExTipFeeTotal,
			TransactionType: enum.CompleteOrderTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.shipper_add_ex_tip_fee_total_to_exgo_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}
	}

	// Chuyển tổng tiền boa phát sinh thêm từ shipper cho driver
	if params.DriverRc.Data.ExTipFeeTotal > 0 {
		// Hệ thống tạm trừ tổng tiền boa phát sinh mà driver đc nhận vào ví khả dụng Exgo
		// và chuyển sang cho ví khả dụng của driver
		paramsTemp := UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet, // Special case when EXGO send $ to another wallet
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     -cmMath.RoundUp(params.DriverRc.Data.ExTipFeeTotal, 2),
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_ex_tip_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền boa phát sinh mà hệ thống đang tạm giữ phía trên vào ví khả dụng của driver
		paramsTemp = UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ExgoWallet,
			PayeeWallet:     &params.DriverWallet,
			ChangeValue:     cmMath.RoundUp(params.DriverRc.Data.ExTipFeeTotal, 2),
			TransactionType: enum.CompleteOrderTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.exgo_add_ex_tip_fee_total_to_driver_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}
	}
	return nil
}

func (bus *BUS) waitingFeeTotalWhenCompleted(c cmContext.CustomContext, tx *sqlx.Tx, params ParamsForHandleExtraFeeWhenCompleted) *res.Response {
	// Trừ tổng tiền chờ phát sinh thêm phải trả vào ví khả dụng của shipper
	if params.ShipperRc.Data.ExWaitingFeeTotal > 0 {
		// Hệ thống tạm trừ tổng tiền chờ phát sinh thêm vào ví khả dụng của shipper
		// Để chuyển sang cho ví khả dụng của EXGO
		paramsTemp := UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet,
			PayeeWallet:     &params.ShipperWallet,
			ChangeValue:     -params.ShipperRc.Data.ExWaitingFeeTotal,
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_ex_waiting_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền chờ phát sinh thêm đang được tạm giữ phía trên sang ví khả dụng của EXGO
		paramsTemp = UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ShipperWallet,
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     params.ShipperRc.Data.ExWaitingFeeTotal,
			TransactionType: enum.CompleteOrderTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.shipper_add_ex_waiting_fee_total_to_exgo_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}
	}

	// Thêm tổng tiền chờ phát sinh thêm mà driver đc nhận
	if params.DriverRc.Data.ExWaitingFeeTotal > 0 {
		// Hệ thống tạm trừ tổng tiền chờ phát sinh mà driver đc nhận vào ví khả dụng Exgo
		// và chuyển sang cho ví khả dụng của driver
		paramsTemp := UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet, // Special case when EXGO send $ to another wallet
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     -cmMath.RoundUp(params.DriverRc.Data.ExWaitingFeeTotal, 2),
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_ex_waiting_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền chờ phát sinh đang được hệ thống giữ phía trên vào ví khả dụng của driver
		paramsTemp = UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ExgoWallet,
			PayeeWallet:     &params.DriverWallet,
			ChangeValue:     cmMath.RoundUp(params.DriverRc.Data.ExWaitingFeeTotal, 2),
			TransactionType: enum.CompleteOrderTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.exgo_add_ex_waiting_fee_total_to_driver_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}
	}
	return nil
}

func (bus *BUS) otherFeeTotalWhenCompleted(c cmContext.CustomContext, tx *sqlx.Tx, params ParamsForHandleExtraFeeWhenCompleted) *res.Response {
	// Trừ tổng tiền "chi phí khác" phát sinh thêm từ ví khả dụng của shipper vào exgo
	// Chi phí này đc driver thêm vào trong lúc chạy đơn hàng
	if params.ShipperRc.Data.ExOtherFeeTotal > 0 {
		// Hệ thống tạm trừ tổng tiền "chi phí khác" phát sinh thêm vào ví khả dụng của shipper
		// Để chuyển sang cho ví khả dụng của EXGO
		paramsTemp := UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet,
			PayeeWallet:     &params.ShipperWallet,
			ChangeValue:     -params.ShipperRc.Data.ExOtherFeeTotal,
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_ex_other_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền "chi phí khác" được hệ thống tạm giữ phía trên cho ví khả dụng của EXGO
		paramsTemp = UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ShipperWallet,
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     params.ShipperRc.Data.ExOtherFeeTotal,
			TransactionType: enum.CompleteOrderTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.shipper_add_ex_other_fee_total_to_exgo_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}
	}

	// Chuyển tổng tiền "chi phí khác" từ ví exgo vào lại ví khả dụng của driver
	if params.DriverRc.Data.ExOtherFeeTotal > 0 {
		// Hệ thống tạm trừ tổng tiền "chi phí khác" phát sinh mà driver đc nhận vào ví khả dụng Exgo
		// Sau đó chuyển sang cho ví khả dụng của driver
		paramsTemp := UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet, // Special case when EXGO send $ to another wallet
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     -cmMath.RoundUp(params.DriverRc.Data.ExOtherFeeTotal, 2),
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_ex_other_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền "chi phí khác" vào ví khả dụng của driver từ ví khả dụng của exgo
		paramsTemp = UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ExgoWallet,
			PayeeWallet:     &params.DriverWallet,
			ChangeValue:     cmMath.RoundUp(params.DriverRc.Data.ExOtherFeeTotal, 2),
			TransactionType: enum.CompleteOrderTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.exgo_add_ex_other_fee_total_to_driver_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}
	}
	return nil
}

func (bus *BUS) addFineFeeToWallet(c cmContext.CustomContext, tx *sqlx.Tx, params ParamsForHandleCanceledOrder) *res.Response {
	if c.TokenInfo.IsManagerUser() {
		return nil
	}

	fineFee := 0.0
	// TODO: Hiện tại chỉ tính cho Shipper. Chưa có logic khi những role khác cancel
	if c.TokenInfo.IsShipper() {
		// Validate vehicleId
		vehicleId := cmEnum.ContainerVehicleType.Str()
		if cmEnum.GetTransportTypeEnum(params.ReqInfo.Order.TransportType) == cmEnum.VanOrder {
			vehicleId = params.ReqInfo.Order.VehicleID
		}
		// Get payment infor setting
		pmDriver, getErr := bus.Repo.GetPaymentSettingDataByRole(c, vehicleId, cmEnum.DriverRole)
		if pmDriver == nil || getErr {
			if err := tx.Rollback(); err != nil {
				log.ErrorCtx(c, "Rollback addFineFeeToWallet()! Error:", err)
			}
			rs := res.Message(http.StatusBadRequest, "res_msg.payment.not_found_payment_setting_data", c.GetLocale())
			return &rs
		}
		fineFee = calculateFineFeeWhenCancelOrder(c, params.ReqInfo, *pmDriver)
	}

	// - Bước 1:
	// Hệ thống Trừ tiền phạt vào ví tương ứng
	paramsForUpdateWallet := UpdateMoneyForWalletParams{
		Order:           params.ReqInfo.Order,
		ReceiptID:       &params.ReqInfo.ShipperReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     &SysWallet,
		ChangeValue:     -fineFee,
		TransactionType: enum.SysTransactionStatus.Str(),
		RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
	}
	// Vào ví SHIPPER
	if c.TokenInfo.IsShipper() {
		paramsForUpdateWallet.PayeeWallet = params.Wallets.ShipperWallet
		paramsForUpdateWallet.Description = string(lang.I18n().T(c.GetLocale(),
			"res_msg.transaction.available_balance.sys_subtract_fine_fee_from_shipper_description"))
	} else if c.TokenInfo.IsDriver() {
		// Vào ví Truck Operator
		if len(params.ReqInfo.Order.TruckOperatorID) > 0 {
			paramsForUpdateWallet.PayeeWallet = params.Wallets.TruckOperatorWallet
			paramsForUpdateWallet.Description = string(lang.I18n().T(c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_fine_fee_from_truck_operator_description"))
		} else { // Vào ví DRIVER
			paramsForUpdateWallet.PayeeWallet = params.Wallets.DriverWallet
			paramsForUpdateWallet.Description = string(lang.I18n().T(c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_fine_fee_from_driver_description"))
		}
	} else if c.TokenInfo.IsTruckOperator() { // Vào ví Truck Operator
		paramsForUpdateWallet.PayeeWallet = params.Wallets.TruckOperatorWallet
		paramsForUpdateWallet.Description = string(lang.I18n().T(c.GetLocale(),
			"res_msg.transaction.available_balance.sys_subtract_fine_fee_from_truck_operator_description"))
	}

	errRs := bus.updateMoneyInWallet(c, tx, paramsForUpdateWallet)
	if errRs != nil {
		return errRs
	}

	// Chuyển tiền phạt Hệ thống đã trừ vào ví của EXGO
	paramsForUpdateWallet = UpdateMoneyForWalletParams{
		Order:           params.ReqInfo.Order,
		ReceiptID:       &params.ReqInfo.ShipperReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayeeWallet:     params.Wallets.ExgoWallet,
		ChangeValue:     fineFee,
		TransactionType: enum.CancelOrderTransactionStatus.Str(),
		RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
	}
	// Từ ví của SHIPPER
	if c.TokenInfo.IsShipper() {
		paramsForUpdateWallet.PayerWallet = params.Wallets.ShipperWallet
		paramsForUpdateWallet.Description = string(lang.I18n().T(c.GetLocale(),
			"res_msg.transaction.available_balance.shipper_add_fine_fee_to_exgo_description"))
	} else if c.TokenInfo.IsDriver() {
		// Từ ví của Truck Operator
		if len(params.ReqInfo.Order.TruckOperatorID) > 0 {
			paramsForUpdateWallet.PayerWallet = params.Wallets.TruckOperatorWallet
			paramsForUpdateWallet.Description = string(lang.I18n().T(c.GetLocale(),
				"res_msg.transaction.available_balance.truck_operator_add_fine_fee_to_exgo_description"))
		} else { // Từ ví của DRIVER
			paramsForUpdateWallet.PayerWallet = params.Wallets.DriverWallet
			paramsForUpdateWallet.Description = string(lang.I18n().T(c.GetLocale(),
				"res_msg.transaction.available_balance.driver_add_fine_fee_to_exgo_description"))
		}
	} else if c.TokenInfo.IsTruckOperator() { // Từ ví của Truck Operator
		paramsForUpdateWallet.PayerWallet = params.Wallets.TruckOperatorWallet
		paramsForUpdateWallet.Description = string(lang.I18n().T(c.GetLocale(),
			"res_msg.transaction.available_balance.truck_operator_add_fine_fee_to_exgo_description"))
	}
	errRs = bus.updateMoneyInWallet(c, tx, paramsForUpdateWallet)
	if errRs != nil {
		return errRs
	}

	// - Bước 2: Nếu đơn hàng này đã có tài xế chấp nhận và không thuộc truck operator nào thì phải chuyển tiền cho tài xế
	if c.TokenInfo.IsShipper() && params.ReqInfo.Order.WasDriverAccepted() && len(params.ReqInfo.Order.TruckOperatorID) == 0 {
		// Trừ tiền phạt vào ví khả dụng của EXGO
		paramsForUpdateWallet = UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.ShipperReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet,
			PayeeWallet:     params.Wallets.ExgoWallet,
			ChangeValue:     -fineFee,
			TransactionType: enum.SysTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.sys_subtract_fine_fee_from_exgo_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, paramsForUpdateWallet)
		if errRs != nil {
			return errRs
		}

		// Thêm tiền phạt vào ví DRIVER
		paramsForUpdateWallet = UpdateMoneyForWalletParams{
			Order:           params.ReqInfo.Order,
			ReceiptID:       &params.ReqInfo.ShipperReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     params.Wallets.ExgoWallet,
			PayeeWallet:     params.Wallets.DriverWallet,
			ChangeValue:     fineFee,
			TransactionType: enum.CancelOrderTransactionStatus.Str(),
			RequestInfo:     ParseTokenToStr(c.GetTokenInfo()),
			Description: string(lang.I18n().T(
				c.GetLocale(),
				"res_msg.transaction.available_balance.exgo_add_fine_fee_to_driver_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(c, tx, paramsForUpdateWallet)
		if errRs != nil {
			return errRs
		}
	}
	return nil
}

func calculateFineFeeWhenCancelOrder(c cmContext.CustomContext, od req.CancelOrder, pmSetting model.PaymentSettingData) float64 {
	C := pmSetting.BaseFare + pmSetting.BaseFare*(pmSetting.BookingFee+pmSetting.TruckOperatorProfit)
	a := pmSetting.UnitPrice + pmSetting.UnitPrice*(pmSetting.BookingFee+pmSetting.TruckOperatorProfit)
	fee := 0.0

	getFineFeeForUpcoming := func() (isUpcoming bool) {
		// Validate for UpComing status
		nowUTC := time.Now().UTC()
		upcomingHours, err := strconv.Atoi(os.Getenv("UPCOMING_HOURS"))
		if err != nil {
			log.ErrorCtx(c, "Convert UPCOMING_HOURS! Error: ", err)
		}
		scheduleTime := od.Order.FirstCheckIn().Add(time.Duration(-upcomingHours) * time.Hour)
		if nowUTC.After(scheduleTime) {
			fee = cmMath.RoundUp(C*25.0/100, 2)
			return true
		}
		return false
	}

	switch cmEnum.GetOrderStatusEnum(od.Order.Status) {
	case cmEnum.MatchingOrderStatus:
		if !getFineFeeForUpcoming() {
			fee = cmMath.RoundUp(C*5.0/100, 2)
		}
	case cmEnum.DriverAcceptedOrderStatus:
		if !getFineFeeForUpcoming() {
			fee = cmMath.RoundUp(C*10.0/100, 2)
		}
	case cmEnum.StartedTripOrderStatus:
		fee = cmMath.RoundUp(C, 2)
	case cmEnum.OnTripOrderStatus:
		fee = cmMath.RoundUp(float64(od.TravelledDistance/1000.0)*a, 2)
	}
	return fee
}
