package bus

import (
	cmContext "bitbucket.org/exgo-microservices/exgo-common/context"
	"bitbucket.org/exgo-microservices/exgo-common/lang"
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmMath "bitbucket.org/exgo-microservices/exgo-common/math"
	"bitbucket.org/exgo-microservices/exgo-common/slice"
	modelSE "bitbucket.org/exgo-microservices/exgo-security/model"
	"fmt"
	"github.com/jinzhu/copier"
	"github.com/labstack/echo"
	"net/http"
	"payment-service/bus/service"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/model/res"
	"payment-service/repository/model"
)

// GetListTransactionOfUser return transactions of user
func (bus *BUS) GetListTransactionOfUser(c echo.Context, token modelSE.TokenInfo, usID string, paramsReq req.FilterParams) res.Response {
	ctx, cancel := cmContext.InitCtx(c, bus.CtxTimeout)
	defer cancel()
	log.InfofCtx(ctx, "Get list transaction of user ID: %s. Request data: %+v", usID, paramsReq)

	if paramsReq.SortBy == "" {
		paramsReq.SortBy = "created_at"
	}
	if paramsReq.SortType == "" {
		paramsReq.SortType = "DESC"
	}

	// Set to in one day if another filter date nil
	if paramsReq.StartDate != nil || paramsReq.EndDate != nil {
		if paramsReq.StartDate == nil {
			paramsReq.StartDate = paramsReq.EndDate
		} else if paramsReq.EndDate == nil {
			paramsReq.EndDate = paramsReq.StartDate
		}
	}

	// Get transaction history list for user
	tsHistories, getErr := bus.Repo.GetTransHistoriesOfUser(ctx, usID, paramsReq)
	if getErr {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.history.not_found_list", bus.Locale)
	}
	if tsHistories == nil {
		return res.Data(http.StatusOK, "res_msg.history.get_list_success", bus.Locale,
			map[string]interface{}{
				"transaction_histories": []model.TransactionHistory{},
			},
		)
	}

	tsHistoriesRs := []res.TransactionHistory{}
	for _, ts := range tsHistories {
		tempRs := res.TransactionHistory{}
		if err := copier.Copy(&tempRs, &ts); err != nil {
			log.Errorf(CopierError, err, ts)
		}
		tempRs.Name = string(lang.I18n().T(bus.Locale,
			fmt.Sprintf("res_msg.transaction_history.%s", enum.GetTransactionStatusEnum(ts.TransactionType).Str()),
			map[string]interface{}{
				"order_id": ts.OrderID,
			}))

		// If transaction type is Cancel. Add - before
		specialStatues := map[string]bool{
			enum.ConfirmReceiptTransactionStatus.Str(): true,
			enum.CancelOrderTransactionStatus.Str():    true,
		}
		if specialStatues[ts.TransactionType] {
			ts.ChangeValue = -ts.ChangeValue
		}
		tempRs.ChangeValue = cmMath.Round(ts.ChangeValue)
		tsHistoriesRs = append(tsHistoriesRs, tempRs)
	}

	return res.Data(http.StatusOK, "res_msg.history.get_list_success", bus.Locale,
		map[string]interface{}{
			"transaction_histories": tsHistoriesRs,
		},
	)
}

// GetListTransactionOfUser return transactions of user
func (bus *BUS) GetTopupTransactionHistoriesByFilter(c echo.Context, token modelSE.TokenInfo, paramsReq req.FilterParams) res.Response {
	ctx, cancel := cmContext.InitCtx(c, bus.CtxTimeout)
	defer cancel()
	log.InfofCtx(ctx, "Get topup transaction histories. Request data: %+v", paramsReq)

	if paramsReq.SortBy == "" {
		paramsReq.SortBy = "created_at"
	}
	if paramsReq.SortType == "" {
		paramsReq.SortType = "DESC"
	}

	// Set to in one day if another filter date nil
	if paramsReq.StartDate != nil || paramsReq.EndDate != nil {
		if paramsReq.StartDate == nil {
			paramsReq.StartDate = paramsReq.EndDate
		} else if paramsReq.EndDate == nil {
			paramsReq.EndDate = paramsReq.StartDate
		}
	}

	// Get topu transaction history list
	tsHistories, getErr := bus.Repo.GetTopupTransHistoriesByFilter(ctx, paramsReq)
	if tsHistories == nil || getErr {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.history.not_found_list", bus.Locale)
	}

	// Call user-service to update data for Payee (Shipper)
	payeeIDs := getPayeeIDsFromTopupTransaction(tsHistories)
	ok, shippersRs := service.GetShippersByIDs(ctx, bus.GetTokenStr(), payeeIDs)
	if !ok {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.history.get_list_user_fail", bus.Locale)
	}

	tsHistoriesRs := []res.TopupTransactionHistory{}
	for _, ts := range tsHistories {
		tempRs := res.TopupTransactionHistory{}
		if err := copier.Copy(&tempRs, &ts); err != nil {
			log.Errorf(CopierError, err, ts)
		}
		for _, sh := range shippersRs.Data.Shippers {
			if ts.PayeeID == sh.ID {
				tempRs.PayeeName = sh.Name
				tempRs.PayeeAvatarURL = sh.AvatarURL
				tempRs.PayeePhone = sh.Phone
				break
			}
		}
		tsHistoriesRs = append(tsHistoriesRs, tempRs)
	}

	// Get total topup transaction history list
	total, getErr := bus.Repo.GetTotalTopupTransHistoriesByFilter(ctx, paramsReq)
	if getErr {
		return res.Message(http.StatusBadRequest, "res_msg.transaction.history.can_not_count", bus.Locale)
	}

	return res.Data(http.StatusOK, "res_msg.transaction.history.get_list_success", bus.Locale,
		map[string]interface{}{
			"transaction_histories": tsHistoriesRs,
			"count":                 total,
		},
	)
}

// ------- Private Funcs -------
func getPayeeIDsFromTopupTransaction(tses []*model.TopupTransactionHistory) (ids []string) {
	for _, ts := range tses {
		ids = append(ids, ts.PayeeID)
	}
	return slice.Unique(ids)
}
