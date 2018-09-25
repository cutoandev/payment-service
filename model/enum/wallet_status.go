package enum

import "strings"

// WalletStatus uses for Wallet struct
type WalletStatus int

const (
	// UnknownWallet is default status
	UnknownWallet WalletStatus = 0
	// ActiveWallet uses when wallet is active
	ActiveWallet WalletStatus = 1
	// InactiveWallet uses when wallet is inactive
	InactiveWallet WalletStatus = 2
	// LockedWallet uses when wallet is blocked
	LockedWallet WalletStatus = 3
)

func (s WalletStatus) String() string {
	switch s {
	case ActiveWallet:
		return "Active"
	case InactiveWallet:
		return "Inactive"
	case LockedWallet:
		return "Locked"
	default:
		return ""
	}
}

// Int parses enum to int
func (s WalletStatus) Int() int {
	switch s {
	case ActiveWallet:
		return int(ActiveWallet)
	case InactiveWallet:
		return int(InactiveWallet)
	case LockedWallet:
		return int(LockedWallet)
	default:
		return int(UnknownWallet)
	}
}

// GetWalletStatusEnum : return const by id
func GetWalletStatusEnum(s string) WalletStatus {
	switch strings.ToLower(s) {
	case strings.ToLower(ActiveWallet.String()):
		return ActiveWallet
	case strings.ToLower(InactiveWallet.String()):
		return InactiveWallet
	case strings.ToLower(LockedWallet.String()):
		return LockedWallet
	default:
		return UnknownWallet
	}
}

// GetWalletStatusEnumByInt : return const by id
func GetWalletStatusEnumByInt(index int) WalletStatus {
	switch index {
	case 1:
		return ActiveWallet
	case 2:
		return InactiveWallet
	case 3:
		return LockedWallet
	default:
		return UnknownWallet
	}
}
