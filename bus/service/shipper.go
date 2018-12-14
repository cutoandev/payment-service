package service

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"payment-service/model/service"
	"strconv"
	"strings"
	"time"
)

// GetShippersByIDs gets shipper information from User Service
func GetShippersByIDs(ctx context.Context, token string, ids []string) (ok bool, res *service.Shippers) {
	timeout, _ := strconv.Atoi(os.Getenv("CONTEXT_TIMEOUT"))
	ctx, cncl := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cncl()

	if len(ids) == 0 {
		return true, &service.Shippers{}
	}
	IDsB, _ := json.Marshal(service.IDs{IDs: ids})
	serviceURL := fmt.Sprintf("%s/v1/shipper/list", os.Getenv("USER_SERVICE"))
	req, err := http.NewRequest(http.MethodPost, serviceURL, strings.NewReader(string(IDsB)))

	if err != nil {
		log.Errorf("Error when call user-service: %s. Error: %s", serviceURL, err.Error())
		return false, nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Authorization", "Bearer "+token)
	req.Header.Add("Token-Internal", os.Getenv("TOKEN_INTERNAL"))

	resp, err := http.DefaultClient.Do(req.WithContext(ctx))
	if err != nil {
		log.Errorf("Response from API %s gets error: ", serviceURL, err)
		return false, nil
	}

	defer resp.Body.Close()

	bodyBytes, _ := ioutil.ReadAll(resp.Body)
	if err := json.Unmarshal(bodyBytes, &res); err != nil {
		log.ErrorCtx(ctx, "Can not Unmarshal in GetShippersByIDs() func. ", err)
		return false, nil
	}
	if resp.StatusCode < 200 || 300 <= resp.StatusCode {
		log.Errorf("Can not get shippers information has IDs: %s via URL %s . Respone: %+v", ids, serviceURL, res)
		return false, nil
	}
	return true, res
}
