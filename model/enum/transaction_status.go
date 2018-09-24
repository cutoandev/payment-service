package enum

import "strings"

// TransactionStatus uses for Wallet struct
type TransactionStatus int

const (
	// UnknownTransactionStatus is default status
	UnknownTransactionStatus TransactionStatus = 0
	// TopupTransactionStatus uses when wallet is active
	TopupTransactionStatus TransactionStatus = 1
	// CompleteOrderTransactionStatus uses when complete order
	CompleteOrderTransactionStatus TransactionStatus = 2
)

func (s TransactionStatus) String() string {
	switch s {
	case TopupTransactionStatus:
		return "TopupTransaction"
	case CompleteOrderTransactionStatus:
		return "CompleteOrderTransaction"
	default:
		return ""
	}
}

// Int parses enum to int
func (s TransactionStatus) Int() int {
	switch s {
	case TopupTransactionStatus:
		return int(TopupTransactionStatus)
	case CompleteOrderTransactionStatus:
		return int(CompleteOrderTransactionStatus)
	default:
		return int(UnknownTransactionStatus)
	}
}

// GetTransactionStatusEnum : return const by id
func GetTransactionStatusEnum(s string) TransactionStatus {
	switch strings.ToLower(s) {
	case strings.ToLower(TopupTransactionStatus.String()):
		return TopupTransactionStatus
	case strings.ToLower(CompleteOrderTransactionStatus.String()):
		return CompleteOrderTransactionStatus
	default:
		return UnknownTransactionStatus
	}
}

// GetTransactionStatusEnumByInt : return const by id
func GetTransactionStatusEnumByInt(index int) TransactionStatus {
	switch index {
	case 1:
		return TopupTransactionStatus
	case 2:
		return CompleteOrderTransactionStatus
	default:
		return UnknownTransactionStatus
	}
}
