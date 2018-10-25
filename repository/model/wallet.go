package model

import "payment-service/model/enum"

type (
	// Wallet is table in DB
	Wallet struct {
		ID               string  `db:"id" structs:"id"`
		UserID           string  `db:"user_id" structs:"user_id"`
		UserName         string  `db:"-" structs:"user_name"`
		UserRole         int     `db:"user_role" structs:"user_role"`
		Status           int     `db:"status" structs:"status"`
		AvailableBalance float64 `db:"available_balance" structs:"available_balance"`
		LedgerBalance    float64 `db:"ledger_balance" structs:"ledger_balance"`
		BaseModel        `structs:"base_model"`
	}
)

// ------- copier -------
func (wl Wallet) StatusStr() string {
	return enum.GetWalletStatusEnumByInt(wl.Status).String()
}
