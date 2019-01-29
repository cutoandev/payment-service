package util

import (
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
)

func CanGetFineFee(status cmEnum.OrderStatus) bool {
	statusesAllowDelete := map[int]bool{
		cmEnum.MatchingOrderStatus.Int():              true,
		cmEnum.TruckOperatorAcceptedOrderStatus.Int(): true,
		cmEnum.DriverAcceptedOrderStatus.Int():        true,
		cmEnum.StartedTripOrderStatus.Int():           true,
		cmEnum.OnTripOrderStatus.Int():                true,
	}
	return statusesAllowDelete[status.Int()]
}
