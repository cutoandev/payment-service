package enum

import "strings"

// WalletStatus uses for Wallet struct
type WalletStatus int

const (
	// UnknownWallet is default status
	UnknownWallet WalletStatus = iota
	// ActiveWallet uses when wallet is active
	ActiveWallet
	// InactiveWallet uses when wallet is inactive
	InactiveWallet
	// LockedWallet uses when wallet is blocked
	LockedWallet
)

func (s WalletStatus) Str() string {
	return []string{"", "Active", "Inactive", "Locked"}[s]
}

// Int parses enum to int
func (s WalletStatus) Int() int {
	return int(s)
}

// GetWalletStatusEnum : return const by id
func GetWalletStatusEnum(s string) WalletStatus {
	switch strings.ToLower(s) {
	case strings.ToLower(ActiveWallet.Str()):
		return ActiveWallet
	case strings.ToLower(InactiveWallet.Str()):
		return InactiveWallet
	case strings.ToLower(LockedWallet.Str()):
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
	return []WalletStatus{
		UnknownWallet,
		ActiveWallet,
		InactiveWallet,
		LockedWallet}[index]
}
