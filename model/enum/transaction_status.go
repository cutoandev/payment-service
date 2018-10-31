package enum

import "strings"

type TransactionType int

const (
	// UnknownTransactionStatus is default status
	UnknownTransactionStatus TransactionType = iota
	// TopupTransactionStatus uses when wallet is active
	TopupTransactionStatus
	// ConfirmReceiptTransactionStatus uses when complete order
	ConfirmReceiptTransactionStatus
	// CompleteOrderTransactionStatus uses when complete order
	CompleteOrderTransactionStatus
	// SysTransactionStatus temporary transaction of system
	SysTransactionStatus
	// CancelOrderTransactionStatus uses when cancel order
	CancelOrderTransactionStatus
)

func (s TransactionType) Str() string {
	return []string{"",
		"Topup",
		"ConfirmReceipt",
		"CompleteOrder",
		"System",
		"CancelOrder"}[s]
}

// Int parses enum to int
func (s TransactionType) Int() int {
	return int(s)
}

// GetTransactionStatusEnum : return const by id
func GetTransactionStatusEnum(s string) TransactionType {
	switch strings.ToLower(s) {
	case strings.ToLower(TopupTransactionStatus.Str()):
		return TopupTransactionStatus
	case strings.ToLower(ConfirmReceiptTransactionStatus.Str()):
		return ConfirmReceiptTransactionStatus
	case strings.ToLower(CompleteOrderTransactionStatus.Str()):
		return CompleteOrderTransactionStatus
	case strings.ToLower(SysTransactionStatus.Str()):
		return SysTransactionStatus
	case strings.ToLower(CancelOrderTransactionStatus.Str()):
		return CancelOrderTransactionStatus
	default:
		return UnknownTransactionStatus
	}
}

// GetTransactionStatusEnumByInt : return const by id
func GetTransactionStatusEnumByInt(index int) TransactionType {
	return []TransactionType{
		UnknownTransactionStatus,
		TopupTransactionStatus,
		ConfirmReceiptTransactionStatus,
		CompleteOrderTransactionStatus,
		SysTransactionStatus,
		CancelOrderTransactionStatus}[index]
}
