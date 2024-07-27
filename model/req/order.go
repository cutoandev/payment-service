package req

import (
  cmEnum "gitlab.com/greensys1/common/model/enum"
  timeUtil "gitlab.com/greensys1/common/time"
  "time"
)

type (
  OrderBaseInfo struct {
    ID              string `json:"id" valid:"required,emoji,length(6|30)"`
    Status          string `json:"status" valid:"required,emoji"`
    PaymentType     string `json:"payment_type" valid:"required,emoji,in(Cash)"`
    ShipperID       string `json:"shipper_id" valid:"required,emoji,length(20|30)"`
    DriverID        string `json:"driver_id" valid:"emoji,length(20|30)"`
    TruckOperatorID string `json:"truck_operator_id" valid:"emoji,length(20|30)"`
    TransportType   string `json:"transport_type" valid:"required,emoji"`
    TrunkID         string `json:"trunk_id" valid:"required,emoji"`
    FirstCheckInStr string `json:"first_check_in" valid:"required,rfc3339"`
  }

  ConfirmReceipt struct {
    Order     OrderBaseInfo `json:"order" valid:"required"`
    ReceiptID string        `json:"receipt_id" valid:"required,emoji,length(20|30)"`
  }

  CompleteOrder struct {
    Order            OrderBaseInfo `json:"order" valid:"required"`
    DriverReceiptID  string        `json:"driver_receipt_id" valid:"required,emoji,length(20|30)"`
    ShipperReceiptID string        `json:"shipper_receipt_id" valid:"required,emoji,length(20|30)"`
  }

  CancelOrder struct {
    Order             OrderBaseInfo `json:"order" valid:"required"`
    DriverReceiptID   string        `json:"driver_receipt_id" valid:"required,emoji,length(20|30)"`
    ShipperReceiptID  string        `json:"shipper_receipt_id" valid:"required,emoji,length(20|30)"`
    UpcomingHours     float64       `json:"upcoming_hours" valid:"required"`
    TravelledDistance int           `json:"travelled_distance"`
  }
)

func (od OrderBaseInfo) FirstCheckIn() *time.Time {
  parsedTime, ok := timeUtil.ParseTimeUTC(od.FirstCheckInStr)
  if !ok {
    return nil
  }
  return parsedTime
}

func (od OrderBaseInfo) WasDriverAccepted() bool {
  switch cmEnum.GetOrderStatusEnum(od.Status) {
  case cmEnum.DriverAcceptedOrderStatus, cmEnum.StartedTripOrderStatus, cmEnum.OnTripOrderStatus, cmEnum.CompletedOrderStatus:
    return true
  }
  return false
}
