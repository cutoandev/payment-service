package enum

import "strings"

type ReceiptStatus int

const (
	// UnknownReceiptStatus is default status
	UnknownReceipt ReceiptStatus = iota
	// OpeningReceipt uses when receipt still can be updated
	OpeningReceipt
	// LockedReceipt uses when shipper confirm, and this receipt can not be updated anymore
	LockedReceipt
)

func (r ReceiptStatus) Str() string {
	return []string{"", "Opening", "Locked"}[r]
}

// Int parses enum to int
func (r ReceiptStatus) Int() int {
	return int(r)
}

// GetReceiptStatusEnum : return const by id
func GetReceiptStatusEnum(s string) ReceiptStatus {
	switch strings.ToLower(s) {
	case strings.ToLower(OpeningReceipt.Str()):
		return OpeningReceipt
	case strings.ToLower(LockedReceipt.Str()):
		return LockedReceipt
	default:
		return UnknownReceipt
	}
}

// GetReceiptStatusEnumByInt : return const by id
func GetReceiptStatusEnumByInt(index int) ReceiptStatus {
	return []ReceiptStatus{UnknownReceipt, OpeningReceipt, LockedReceipt}[index]
}
