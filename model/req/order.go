package req

import (
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	timeUtil "bitbucket.org/exgo-microservices/exgo-common/time"
	"time"
)

type (
	ConfirmReceipt struct {
		Order struct {
			ID          string `json:"id" valid:"required,emoji,length(20|30)"`
			Status      string `json:"status" valid:"required,emoji"`
			PaymentType string `json:"payment_type" valid:"required,emoji,in(Cash)"`
		} `json:"order" valid:"required"`
		ShipperID string `json:"shipper_id" valid:"required,emoji,length(20|30)"`
		ReceiptID string `json:"receipt_id" valid:"required,emoji,length(20|30)"`
	}

	CompleteOrder struct {
		OrderID          string `json:"order_id" valid:"required,emoji,length(20|30)"`
		ShipperID        string `json:"shipper_id" valid:"required,emoji,length(20|30)"`
		DriverID         string `json:"driver_id" valid:"required,emoji,length(20|30)"`
		DriverReceiptID  string `json:"driver_receipt_id" valid:"required,emoji,length(20|30)"`
		ShipperReceiptID string `json:"shipper_receipt_id" valid:"required,emoji,length(20|30)"`
	}

	CancelOrder struct {
		Order            OrderInfo `json:"order" valid:"required"`
		ShipperID        string    `json:"shipper_id" valid:"required,emoji,length(20|30)"`
		DriverID         string    `json:"driver_id" valid:"emoji,length(20|30)"`
		ShipperReceiptID string    `json:"shipper_receipt_id" valid:"required,emoji,length(20|30)"`
		DriverReceiptID  string    `json:"driver_receipt_id" valid:"required,emoji,length(20|30)"`
	}

	OrderInfo struct {
		ID              string `json:"id" valid:"required,emoji,length(20|30)"`
		Status          string `json:"status" valid:"required,emoji"`
		TransportType   string `json:"transport_type" valid:"required,emoji"`
		VehicleID       string `json:"vehicle_id" valid:"required,emoji"`
		FirstCheckInStr string `json:"first_check_in" valid:"required,rfc3339"`
	}
)

func (od OrderInfo) FirstCheckIn() *time.Time {
	parsedTime, ok := timeUtil.ParseTimeUTC(od.FirstCheckInStr)
	if !ok {
		return nil
	}
	return parsedTime
}

func (od OrderInfo) WasDriverAccepted() bool {
	switch cmEnum.GetOrderStatusEnum(od.Status) {
	case cmEnum.DriverAcceptedOrderStatus, cmEnum.OnTripOrderStatus, cmEnum.CompletedOrderStatus:
		return true
	}
	return false
}
