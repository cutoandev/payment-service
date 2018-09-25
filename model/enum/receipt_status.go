package enum

import "strings"

// ReceiptStatus uses for all model
type ReceiptStatus int

const (
	// UnknownReceiptStatus is default status
	UnknownReceipt ReceiptStatus = 0
	// OpeningReceipt uses when receipt still can be updated
	OpeningReceipt ReceiptStatus = 1
	// LockedReceipt uses when shipper confirm, and this receipt can not be updated anymore
	LockedReceipt ReceiptStatus = 2
)

func (s ReceiptStatus) String() string {
	switch s {
	case OpeningReceipt:
		return "Opening"
	case LockedReceipt:
		return "Locked"
	default:
		return ""
	}
}

// Int parses enum to int
func (s ReceiptStatus) Int() int {
	switch s {
	case OpeningReceipt:
		return int(OpeningReceipt)
	case LockedReceipt:
		return int(LockedReceipt)
	default:
		return int(UnknownReceipt)
	}
}

// GetReceiptStatusEnum : return const by id
func GetReceiptStatusEnum(s string) ReceiptStatus {
	switch strings.ToLower(s) {
	case strings.ToLower(OpeningReceipt.String()):
		return OpeningReceipt
	case strings.ToLower(LockedReceipt.String()):
		return LockedReceipt
	default:
		return UnknownReceipt
	}
}

// GetReceiptStatusEnumByInt : return const by id
func GetReceiptStatusEnumByInt(index int) ReceiptStatus {
	switch index {
	case 1:
		return OpeningReceipt
	case 2:
		return LockedReceipt
	default:
		return UnknownReceipt
	}
}
