package enum

import "strings"

// TransactionStatus uses for Wallet struct
type TransactionStatus int

const (
	// UnknownTransactionStatus is default status
	UnknownTransactionStatus TransactionStatus = 0
	// TopupTransactionStatus uses when wallet is active
	TopupTransactionStatus TransactionStatus = 1
	// ConfirmReceiptTransactionStatus uses when complete order
	ConfirmReceiptTransactionStatus TransactionStatus = 2
	// CompleteOrderTransactionStatus uses when complete order
	CompleteOrderTransactionStatus TransactionStatus = 3
	// BadDebtTransactionStatus nợ xấu
	BadDebtTransactionStatus TransactionStatus = 4
	// SysTransactionStatus temporary transaction of system
	SysTransactionStatus TransactionStatus = 5
	// CancelOrderTransactionStatus uses when cancel order
	CancelOrderTransactionStatus TransactionStatus = 6
)

func (s TransactionStatus) String() string {
	switch s {
	case TopupTransactionStatus:
		return "TopupTransaction"
	case ConfirmReceiptTransactionStatus:
		return "ConfirmReceiptTransaction"
	case CompleteOrderTransactionStatus:
		return "CompleteOrderTransaction"
	case BadDebtTransactionStatus:
		return "BadDebtTransaction"
	case SysTransactionStatus:
		return "SysTransaction"
	case CancelOrderTransactionStatus:
		return "CancelOrderTransaction"
	default:
		return ""
	}
}

// Int parses enum to int
func (s TransactionStatus) Int() int {
	switch s {
	case TopupTransactionStatus:
		return int(TopupTransactionStatus)
	case ConfirmReceiptTransactionStatus:
		return int(ConfirmReceiptTransactionStatus)
	case CompleteOrderTransactionStatus:
		return int(CompleteOrderTransactionStatus)
	case BadDebtTransactionStatus:
		return int(BadDebtTransactionStatus)
	case SysTransactionStatus:
		return int(SysTransactionStatus)
	case CancelOrderTransactionStatus:
		return int(CancelOrderTransactionStatus)
	default:
		return int(UnknownTransactionStatus)
	}
}

// GetTransactionStatusEnum : return const by id
func GetTransactionStatusEnum(s string) TransactionStatus {
	switch strings.ToLower(s) {
	case strings.ToLower(TopupTransactionStatus.String()):
		return TopupTransactionStatus
	case strings.ToLower(ConfirmReceiptTransactionStatus.String()):
		return ConfirmReceiptTransactionStatus
	case strings.ToLower(CompleteOrderTransactionStatus.String()):
		return CompleteOrderTransactionStatus
	case strings.ToLower(BadDebtTransactionStatus.String()):
		return BadDebtTransactionStatus
	case strings.ToLower(SysTransactionStatus.String()):
		return SysTransactionStatus
	case strings.ToLower(CancelOrderTransactionStatus.String()):
		return CancelOrderTransactionStatus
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
		return ConfirmReceiptTransactionStatus
	case 3:
		return CompleteOrderTransactionStatus
	case 4:
		return BadDebtTransactionStatus
	case 5:
		return SysTransactionStatus
	case 6:
		return CancelOrderTransactionStatus
	default:
		return UnknownTransactionStatus
	}
}
