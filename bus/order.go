package bus

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmMath "bitbucket.org/exgo-microservices/exgo-common/math"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"context"
	"github.com/jmoiron/sqlx"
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

type ParamsForHandleExtraFeeWhenCompleted struct {
	TokenStr      string
	ReqInfo       req.CompleteOrder
	ShipperRc     svModel.Receipt
	DriverRc      svModel.Receipt
	ShipperWallet model.Wallet
	DriverWallet  model.Wallet
	ExgoWallet    model.Wallet
}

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
		TransactionType: enum.SysTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.sys_subtract_total_from_shipper_description"),
		),
	}
	errRs := bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Add Total price to Exgo's AVAILABLE wallet
	params = UpdateMoneyForWalletParams{
		ShipperID:       &info.ShipperID,
		OrderID:         &info.OrderID,
		ReceiptID:       &info.ReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     shWallet,
		PayeeWallet:     exWallet,
		ChangeValue:     rc.Data.Total,
		TransactionType: enum.ConfirmReceiptTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.add_total_from_shipper_to_exgo_description"),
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

// Send $ back from Exgo's available balance wallet back to shipper's available balance wallet for holding
func (bus *BUS) CancelOrder(ctx context.Context, token modelSE.TokenInfo, infoReq req.CancelOrder) res.Response {
	ctx, cancel := context.WithTimeout(ctx, bus.CtxTimeout)
	defer cancel()
	tokenStr := ParseTokenToStr(token)

	// CheckOwner
	if token.IsShipper() && token.UserID != infoReq.ShipperID {
		return res.Message(http.StatusUnauthorized, "res_msg.receipt.not_owner", bus.Locale)
	}
	// Check receipt of order already canceled or not
	ts, _ := bus.Repo.GetTranHistoryByReceiptIDAndTranType(ctx, infoReq.ShipperReceiptID, enum.CancelOrderTransactionStatus)
	if ts != nil {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.already_cancel_receipt", bus.Locale)
	}

	wg := new(sync.WaitGroup)
	shWallet, exWallet, shipperRc := &model.Wallet{}, &model.Wallet{}, &svModel.Receipt{}
	errShWallet, errExWallet := &res.Response{}, &res.Response{}

	wg.Add(3)
	// Get shipper's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		shWallet, errShWallet = bus.getWallet(ctx, infoReq.ShipperID, cmEnum.ShipperRole)
	}(wg)

	// Get EXGO's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		exWallet, errExWallet = bus.getWallet(ctx, ExgoWalletID, cmEnum.AdminRole)
	}(wg)

	// Call service to get receipt
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		shipperRc = service.GetReceiptByID(bus.Token, infoReq.ShipperReceiptID)
	}(wg)
	wg.Wait()

	if errShWallet != nil {
		return *errShWallet
	}
	if errExWallet != nil {
		return *errExWallet
	}
	if shipperRc == nil {
		return res.Message(http.StatusBadRequest, "res_msg.receipt.not_found", bus.Locale)
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	// Subtract Total price from Exgo's AVAILABLE wallet
	params := UpdateMoneyForWalletParams{
		ShipperID:       &infoReq.ShipperID,
		DriverID:        &infoReq.DriverID,
		OrderID:         &infoReq.OrderID,
		ReceiptID:       &infoReq.ShipperReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     &SysWallet,
		PayeeWallet:     exWallet,
		ChangeValue:     -shipperRc.Data.Total,
		TransactionType: enum.SysTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.sys_subtract_total_from_exgo_description"),
		),
	}
	errRs := bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Add Total price to Shipper's AVAILABLE wallet
	params = UpdateMoneyForWalletParams{
		ShipperID:       &infoReq.ShipperID,
		DriverID:        &infoReq.DriverID,
		OrderID:         &infoReq.OrderID,
		ReceiptID:       &infoReq.ShipperReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     exWallet,
		PayeeWallet:     shWallet,
		ChangeValue:     shipperRc.Data.Total,
		TransactionType: enum.CancelOrderTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.exgo_add_total_to_shipper_description"),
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
		return res.Message(http.StatusBadRequest, "res_msg.transaction.cancel_order_fail", bus.Locale)
	}
	return res.Message(http.StatusOK, "res_msg.transaction.cancel_order_success", bus.Locale)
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
	drWallet, shWallet, exWallet, drRc, shRc := &model.Wallet{}, &model.Wallet{}, &model.Wallet{}, &svModel.Receipt{}, &svModel.Receipt{}
	errDrWallet, errShWallet, errExWallet := &res.Response{}, &res.Response{}, &res.Response{}

	wg.Add(5)
	// Get driver's wallet to validate
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		drWallet, errDrWallet = bus.getWallet(ctx, info.DriverID, cmEnum.DriverRole)
	}(wg)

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

	// Call service to get Driver's receipt
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		drRc = service.GetReceiptByID(bus.Token, info.DriverReceiptID)
	}(wg)

	// Call service to get Shipper's receipt
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		shRc = service.GetReceiptByID(bus.Token, info.ShipperReceiptID)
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
		return res.Message(http.StatusBadRequest, "res_msg.receipt.not_found", bus.Locale)
	}

	// --- Start transaction
	tx := bus.Repo.GetDB().MustBegin()

	// Hệ thống tạm trừ tổng giá trị đã estimate của đơn hàng từ tài khoản khả dụng của exgo để chuyển cho tài xế
	params := UpdateMoneyForWalletParams{
		ShipperID:       &info.ShipperID,
		DriverID:        &info.DriverID,
		OrderID:         &info.OrderID,
		ReceiptID:       &info.DriverReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     &SysWallet, // Special case when EXGO send $ to another wallet
		PayeeWallet:     exWallet,
		ChangeValue:     -cmMath.RoundUp(drRc.Data.Total, 2),
		TransactionType: enum.SysTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.sys_subtract_total_from_exgo_description"),
		),
	}
	errRs := bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	// Chuyển số tiền hệ thống đang tạm giữ phía trên vào tài khoản khả dụng của tài xế
	params = UpdateMoneyForWalletParams{
		ShipperID:       &info.ShipperID,
		DriverID:        &info.DriverID,
		OrderID:         &info.OrderID,
		ReceiptID:       &info.DriverReceiptID,
		BalanceType:     enum.AvailableBalanceType,
		PayerWallet:     exWallet,
		PayeeWallet:     drWallet,
		ChangeValue:     cmMath.RoundUp(drRc.Data.Total, 2),
		TransactionType: enum.CompleteOrderTransactionStatus.Int(),
		RequestInfo:     tokenStr,
		Description: string(lang.I18n().T(
			bus.Locale,
			"res_msg.transaction.available_balance.exgo_add_total_to_driver_description"),
		),
	}
	errRs = bus.updateMoneyInWallet(ctx, tx, params)
	if errRs != nil {
		return *errRs
	}

	paramsForExtraFee := ParamsForHandleExtraFeeWhenCompleted{
		TokenStr:      tokenStr,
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
	errRs = bus.tipFeeTotalWhenCompleted(ctx, tx, paramsForExtraFee)
	if errRs != nil {
		return *errRs
	}

	// Handle bus for WaitingFeeTotal
	errRs = bus.waitingFeeTotalWhenCompleted(ctx, tx, paramsForExtraFee)
	if errRs != nil {
		return *errRs
	}

	// Handle bus for OtherFeeTotal
	errRs = bus.otherFeeTotalWhenCompleted(ctx, tx, paramsForExtraFee)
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

func (bus *BUS) tipFeeTotalWhenCompleted(ctx context.Context, tx *sqlx.Tx, params ParamsForHandleExtraFeeWhenCompleted) *res.Response {
	// Trừ tổng tiền boa phát sinh thêm phải trả mà shipper thêm vào sau khi xác nhận đơn hàng
	if params.ShipperRc.Data.ExTipFeeTotal > 0 {
		mustPay := cmMath.RoundUp(params.ShipperRc.Data.ExTipFeeTotal, 2)
		badDept := 0.0 // Nợ xấu
		// Tiền khả dụng trong ví của shipper không đủ thỉ tạo 1 transaction ghi nợ
		if params.ShipperWallet.AvailableBalance < params.ShipperRc.Data.ExTipFeeTotal {
			mustPay = params.ShipperWallet.AvailableBalance
			badDept = cmMath.RoundUp(params.ShipperRc.Data.ExTipFeeTotal-params.ShipperWallet.AvailableBalance, 2)
		}

		// Hệ thống tạm trừ tổng tiền boa phát sinh thêm vào ví khả dụng của shipper
		// Để chuyển sang cho ví khả dụng của EXGO
		paramsTemp := UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet,
			PayeeWallet:     &params.ShipperWallet,
			ChangeValue:     -mustPay,
			TransactionType: enum.SysTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.sys_subtract_ex_tip_fee_total_from_shipper_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền boa phát sinh thêm được tạm giữ phía trên sang cho ví khả dụng của EXGO
		paramsTemp = UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ShipperWallet,
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     mustPay,
			TransactionType: enum.CompleteOrderTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.shipper_add_ex_tip_fee_total_to_exgo_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Tạo giao dịch nợ xấu từ ví khả dụng của shipper để chuyển cho ví khả dụng của exgo
		if badDept > 0.0 {
			// Hệ thống tạm trừ tiền nợ vào ví shipper để thực hiện giao dịch
			paramsTemp = UpdateMoneyForWalletParams{
				ShipperID:       &params.ReqInfo.ShipperID,
				DriverID:        &params.ReqInfo.DriverID,
				OrderID:         &params.ReqInfo.OrderID,
				ReceiptID:       &params.ReqInfo.DriverReceiptID,
				BalanceType:     enum.AvailableBalanceType,
				PayerWallet:     &SysWallet,
				PayeeWallet:     &params.ShipperWallet,
				ChangeValue:     -badDept,
				TransactionType: enum.SysTransactionStatus.Int(),
				RequestInfo:     params.TokenStr,
				Description: string(lang.I18n().T(
					bus.Locale,
					"res_msg.transaction.available_balance.sys_subtract_bad_dept_from_shipper_description"),
				),
			}
			errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
			if errRs != nil {
				return errRs
			}

			// Chuyển tiền nợ từ ví khả dụng của shipper vào ví khả dụng của exgo và tạo transaction loại nợ xấu
			paramsTemp = UpdateMoneyForWalletParams{
				ShipperID:       &params.ReqInfo.ShipperID,
				DriverID:        &params.ReqInfo.DriverID,
				OrderID:         &params.ReqInfo.OrderID,
				ReceiptID:       &params.ReqInfo.DriverReceiptID,
				BalanceType:     enum.AvailableBalanceType,
				PayerWallet:     &params.ShipperWallet,
				PayeeWallet:     &params.ExgoWallet,
				ChangeValue:     badDept,
				TransactionType: enum.BadDebtTransactionStatus.Int(),
				RequestInfo:     params.TokenStr,
				Description: string(lang.I18n().T(
					bus.Locale,
					"res_msg.transaction.available_balance.shipper_get_bad_dept_from_exgo_description"),
				),
			}
			errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
			if errRs != nil {
				return errRs
			}
		}
	}

	// Chuyển tổng tiền boa phát sinh thêm từ shipper cho driver
	if params.DriverRc.Data.ExTipFeeTotal > 0 {
		// Hệ thống tạm trừ tổng tiền boa phát sinh mà driver đc nhận vào ví khả dụng Exgo
		// và chuyển sang cho ví khả dụng của driver
		paramsTemp := UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet, // Special case when EXGO send $ to another wallet
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     -cmMath.RoundUp(params.DriverRc.Data.ExTipFeeTotal, 2),
			TransactionType: enum.SysTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.sys_subtract_ex_tip_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền boa phát sinh mà hệ thống đang tạm giữ phía trên vào ví khả dụng của driver
		paramsTemp = UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ExgoWallet,
			PayeeWallet:     &params.DriverWallet,
			ChangeValue:     cmMath.RoundUp(params.DriverRc.Data.ExTipFeeTotal, 2),
			TransactionType: enum.CompleteOrderTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.exgo_add_ex_tip_fee_total_to_driver_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}
	}
	return nil
}

func (bus *BUS) waitingFeeTotalWhenCompleted(ctx context.Context, tx *sqlx.Tx, params ParamsForHandleExtraFeeWhenCompleted) *res.Response {
	// Trừ tổng tiền chờ phát sinh thêm phải trả vào ví khả dụng của shipper
	if params.ShipperRc.Data.ExWaitingFeeTotal > 0 {
		mustPay := cmMath.RoundUp(params.ShipperRc.Data.ExWaitingFeeTotal, 2)
		badDept := 0.0 // Nợ xấu
		// Tiền khả dụng trong ví của shipper không đủ thỉ tạo 1 transaction ghi nợ
		if params.ShipperWallet.AvailableBalance < params.ShipperRc.Data.ExWaitingFeeTotal {
			mustPay = params.ShipperWallet.AvailableBalance
			badDept = cmMath.RoundUp(params.ShipperRc.Data.ExWaitingFeeTotal-params.ShipperWallet.AvailableBalance, 2)
		}

		// Hệ thống tạm trừ tổng tiền chờ phát sinh thêm vào ví khả dụng của shipper
		// Để chuyển sang cho ví khả dụng của EXGO
		paramsTemp := UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet,
			PayeeWallet:     &params.ShipperWallet,
			ChangeValue:     -mustPay,
			TransactionType: enum.SysTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.sys_subtract_ex_waiting_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền chờ phát sinh thêm đang được tạm giữ phía trên sang ví khả dụng của EXGO
		paramsTemp = UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ShipperWallet,
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     mustPay,
			TransactionType: enum.CompleteOrderTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.shipper_add_ex_waiting_fee_total_to_exgo_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Tạo giao dịch nợ xấu từ ví khả dụng của shipper để chuyển cho ví khả dụng của exgo
		if badDept > 0.0 {
			// Hệ thống tạm trừ tiền nợ vào ví shipper để thực hiện giao dịch
			paramsTemp = UpdateMoneyForWalletParams{
				ShipperID:       &params.ReqInfo.ShipperID,
				DriverID:        &params.ReqInfo.DriverID,
				OrderID:         &params.ReqInfo.OrderID,
				ReceiptID:       &params.ReqInfo.DriverReceiptID,
				BalanceType:     enum.AvailableBalanceType,
				PayerWallet:     &SysWallet,
				PayeeWallet:     &params.ShipperWallet,
				ChangeValue:     -badDept,
				TransactionType: enum.SysTransactionStatus.Int(),
				RequestInfo:     params.TokenStr,
				Description: string(lang.I18n().T(
					bus.Locale,
					"res_msg.transaction.available_balance.sys_subtract_bad_dept_from_shipper_description"),
				),
			}
			errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
			if errRs != nil {
				return errRs
			}

			// Chuyển tiền nợ từ ví khả dụng của shipper vào ví khả dụng của exgo và tạo transaction loại nợ xấu
			paramsTemp = UpdateMoneyForWalletParams{
				ShipperID:       &params.ReqInfo.ShipperID,
				DriverID:        &params.ReqInfo.DriverID,
				OrderID:         &params.ReqInfo.OrderID,
				ReceiptID:       &params.ReqInfo.DriverReceiptID,
				BalanceType:     enum.AvailableBalanceType,
				PayerWallet:     &params.ShipperWallet,
				PayeeWallet:     &params.ExgoWallet,
				ChangeValue:     badDept,
				TransactionType: enum.BadDebtTransactionStatus.Int(),
				RequestInfo:     params.TokenStr,
				Description: string(lang.I18n().T(
					bus.Locale,
					"res_msg.transaction.available_balance.shipper_get_bad_dept_from_exgo_description"),
				),
			}
			errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
			if errRs != nil {
				return errRs
			}
		}
	}

	// Thêm tổng tiền chờ phát sinh thêm mà driver đc nhận
	if params.DriverRc.Data.ExWaitingFeeTotal > 0 {
		// Hệ thống tạm trừ tổng tiền chờ phát sinh mà driver đc nhận vào ví khả dụng Exgo
		// và chuyển sang cho ví khả dụng của driver
		paramsTemp := UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet, // Special case when EXGO send $ to another wallet
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     -cmMath.RoundUp(params.DriverRc.Data.ExWaitingFeeTotal, 2),
			TransactionType: enum.SysTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.sys_subtract_ex_waiting_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền chờ phát sinh đang được hệ thống giữ phía trên vào ví khả dụng của driver
		paramsTemp = UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ExgoWallet,
			PayeeWallet:     &params.DriverWallet,
			ChangeValue:     cmMath.RoundUp(params.DriverRc.Data.ExWaitingFeeTotal, 2),
			TransactionType: enum.CompleteOrderTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.exgo_add_ex_waiting_fee_total_to_driver_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}
	}
	return nil
}

func (bus *BUS) otherFeeTotalWhenCompleted(ctx context.Context, tx *sqlx.Tx, params ParamsForHandleExtraFeeWhenCompleted) *res.Response {
	// Trừ tổng tiền "chi phí khác" phát sinh thêm từ ví khả dụng của shipper vào exgo
	// Chi phí này đc driver thêm vào trong lúc chạy đơn hàng
	if params.ShipperRc.Data.ExOtherFeeTotal > 0 {
		mustPay := cmMath.RoundUp(params.ShipperRc.Data.ExOtherFeeTotal, 2)
		badDept := 0.0 // Nợ xấu
		// Tiền khả dụng trong ví của shipper không đủ thỉ tạo 1 transaction ghi nợ
		if params.ShipperWallet.AvailableBalance < params.ShipperRc.Data.ExOtherFeeTotal {
			mustPay = params.ShipperWallet.AvailableBalance
			badDept = cmMath.RoundUp(params.ShipperRc.Data.ExOtherFeeTotal-params.ShipperWallet.AvailableBalance, 2)
		}

		// Hệ thống tạm trừ tổng tiền "chi phí khác" phát sinh thêm vào ví khả dụng của shipper
		// Để chuyển sang cho ví khả dụng của EXGO
		paramsTemp := UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet,
			PayeeWallet:     &params.ShipperWallet,
			ChangeValue:     -mustPay,
			TransactionType: enum.SysTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.sys_subtract_ex_other_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền "chi phí khác" được hệ thống tạm giữ phía trên cho ví khả dụng của EXGO
		paramsTemp = UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ShipperWallet,
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     mustPay,
			TransactionType: enum.CompleteOrderTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.shipper_add_ex_other_fee_total_to_exgo_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Tạo giao dịch nợ xấu từ ví khả dụng của shipper để chuyển cho ví khả dụng của exgo
		if badDept > 0.0 {
			// Hệ thống tạm trừ tiền nợ vào ví shipper để thực hiện giao dịch
			paramsTemp = UpdateMoneyForWalletParams{
				ShipperID:       &params.ReqInfo.ShipperID,
				DriverID:        &params.ReqInfo.DriverID,
				OrderID:         &params.ReqInfo.OrderID,
				ReceiptID:       &params.ReqInfo.DriverReceiptID,
				BalanceType:     enum.AvailableBalanceType,
				PayerWallet:     &SysWallet,
				PayeeWallet:     &params.ShipperWallet,
				ChangeValue:     -badDept,
				TransactionType: enum.SysTransactionStatus.Int(),
				RequestInfo:     params.TokenStr,
				Description: string(lang.I18n().T(
					bus.Locale,
					"res_msg.transaction.available_balance.sys_subtract_bad_dept_from_shipper_description"),
				),
			}
			errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
			if errRs != nil {
				return errRs
			}

			// Chuyển tiền nợ từ ví khả dụng của shipper vào ví khả dụng của exgo và tạo transaction loại nợ xấu
			paramsTemp = UpdateMoneyForWalletParams{
				ShipperID:       &params.ReqInfo.ShipperID,
				DriverID:        &params.ReqInfo.DriverID,
				OrderID:         &params.ReqInfo.OrderID,
				ReceiptID:       &params.ReqInfo.DriverReceiptID,
				BalanceType:     enum.AvailableBalanceType,
				PayerWallet:     &params.ShipperWallet,
				PayeeWallet:     &params.ExgoWallet,
				ChangeValue:     badDept,
				TransactionType: enum.BadDebtTransactionStatus.Int(),
				RequestInfo:     params.TokenStr,
				Description: string(lang.I18n().T(
					bus.Locale,
					"res_msg.transaction.available_balance.shipper_get_bad_dept_from_exgo_description"),
				),
			}
			errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
			if errRs != nil {
				return errRs
			}
		}
	}

	// Chuyển tổng tiền "chi phí khác" từ ví exgo vào lại ví khả dụng của driver
	if params.DriverRc.Data.ExOtherFeeTotal > 0 {
		// Hệ thống tạm trừ tổng tiền "chi phí khác" phát sinh mà driver đc nhận vào ví khả dụng Exgo
		// Sau đó chuyển sang cho ví khả dụng của driver
		paramsTemp := UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &SysWallet, // Special case when EXGO send $ to another wallet
			PayeeWallet:     &params.ExgoWallet,
			ChangeValue:     -cmMath.RoundUp(params.DriverRc.Data.ExOtherFeeTotal, 2),
			TransactionType: enum.SysTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.sys_subtract_ex_other_fee_total_from_exgo_description"),
			),
		}
		errRs := bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}

		// Chuyển tổng tiền "chi phí khác" vào ví khả dụng của driver từ ví khả dụng của exgo
		paramsTemp = UpdateMoneyForWalletParams{
			ShipperID:       &params.ReqInfo.ShipperID,
			DriverID:        &params.ReqInfo.DriverID,
			OrderID:         &params.ReqInfo.OrderID,
			ReceiptID:       &params.ReqInfo.DriverReceiptID,
			BalanceType:     enum.AvailableBalanceType,
			PayerWallet:     &params.ExgoWallet,
			PayeeWallet:     &params.DriverWallet,
			ChangeValue:     cmMath.RoundUp(params.DriverRc.Data.ExOtherFeeTotal, 2),
			TransactionType: enum.CompleteOrderTransactionStatus.Int(),
			RequestInfo:     params.TokenStr,
			Description: string(lang.I18n().T(
				bus.Locale,
				"res_msg.transaction.available_balance.exgo_add_ex_other_fee_total_to_driver_description"),
			),
		}
		errRs = bus.updateMoneyInWallet(ctx, tx, paramsTemp)
		if errRs != nil {
			return errRs
		}
	}
	return nil
}
