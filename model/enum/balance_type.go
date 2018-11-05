package enum

import "strings"

type BalanceType int

const (
	// BothBalanceType is available + ledger balance
	BothBalanceType BalanceType = iota
	// AvailableBalanceType is available balance
	AvailableBalanceType
	// LedgerBalanceType is ledger balance
	LedgerBalanceType
)

func (s BalanceType) Str() string {
	return []string{"BothBalance", "AvailableBalance", "LedgerBalance"}[s]
}

// Int parses enum to int
func (s BalanceType) Int() int {
	return int(s)
}

// GetBalanceTypeEnum : return const by id
func GetBalanceTypeEnum(s string) BalanceType {
	switch strings.ToLower(s) {
	case strings.ToLower(AvailableBalanceType.Str()):
		return AvailableBalanceType
	case strings.ToLower(LedgerBalanceType.Str()):
		return LedgerBalanceType
	default:
		return BothBalanceType
	}
}

// GetBalanceTypeEnumByInt : return const by id
func GetBalanceTypeEnumByInt(index int) BalanceType {
	return []BalanceType{BothBalanceType, AvailableBalanceType, LedgerBalanceType}[index]
}
