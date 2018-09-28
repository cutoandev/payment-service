package enum

import "strings"

type BalanceType int

const (
	// BothBalanceType is available + ledger balance
	BothBalanceType BalanceType = 0
	// AvailableBalanceType is available balance
	AvailableBalanceType BalanceType = 1
	// LedgerBalanceType is ledger balance
	LedgerBalanceType BalanceType = 2
)

func (s BalanceType) String() string {
	switch s {
	case AvailableBalanceType:
		return "AvailableBalance"
	case LedgerBalanceType:
		return "LedgerBalance"
	default:
		return "BothBalance"
	}
}

// Int parses enum to int
func (s BalanceType) Int() int {
	switch s {
	case AvailableBalanceType:
		return int(AvailableBalanceType)
	case LedgerBalanceType:
		return int(LedgerBalanceType)
	default:
		return int(BothBalanceType)
	}
}

// GetBalanceTypeEnum : return const by id
func GetBalanceTypeEnum(s string) BalanceType {
	switch strings.ToLower(s) {
	case strings.ToLower(AvailableBalanceType.String()):
		return AvailableBalanceType
	case strings.ToLower(LedgerBalanceType.String()):
		return LedgerBalanceType
	default:
		return BothBalanceType
	}
}

// GetBalanceTypeEnumByInt : return const by id
func GetBalanceTypeEnumByInt(index int) BalanceType {
	switch index {
	case 1:
		return AvailableBalanceType
	case 2:
		return LedgerBalanceType
	default:
		return BothBalanceType
	}
}
