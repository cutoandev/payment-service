package service

import (
	cmContext "bitbucket.org/exgo-microservices/exgo-common/context"
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	"os"
	"payment-service/model/service"
	"strconv"
	"time"
)

// GetReceiptByID gets receipt from order-service
func GetReceiptByID(c cmContext.CustomContext, id string) *service.Receipt {
	timeout, _ := strconv.Atoi(os.Getenv("CONTEXT_TIMEOUT"))
	ctx, cncl := context.WithTimeout(c.GetContext(), time.Duration(timeout)*time.Second)
	defer cncl()

	serviceURL := fmt.Sprintf(
		"%s/v1/receipt/%s?user_role=Shipper&fields=id,base_fare,distance_fee,route_fee,stop_fee,surge,tip_fee_total,total,ex_tip_fees,ex_waiting_fees,ex_other_fees",
		os.Getenv("ORDER_SERVICE"), id)
	req, err := http.NewRequest(http.MethodGet, serviceURL, nil)

	if err != nil {
		log.ErrorCtx(c, "Error when call order-service: %s. Error: %s", serviceURL, err.Error())
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add(echo.HeaderXRequestID, c.GetContext().Value(echo.HeaderXRequestID).(string))
	req.Header.Add("Authorization", "Bearer "+c.GetTokenStr())
	req.Header.Add("Token-Internal", os.Getenv("TOKEN_INTERNAL"))

	resp, err := http.DefaultClient.Do(req.WithContext(ctx))
	if err != nil {
		log.ErrorCtx(c, "Response for API gets error: ", err)
		return nil
	}
	defer resp.Body.Close()

	bodyBytes, _ := ioutil.ReadAll(resp.Body)
	var rcRes = new(service.Receipt)
	if err := json.Unmarshal(bodyBytes, &rcRes); err != nil {
		log.ErrorCtx(c, "Can not Unmarshal in GetReceiptByID() func. ", err)
		return nil
	}

	if 400 <= resp.StatusCode {
		log.ErrorfCtx(c, "Can not get receipt information has ID: %s via URL %s . Respone: %+v", id, serviceURL, rcRes)
		return nil
	}
	return rcRes
}
