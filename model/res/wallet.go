package res

type (
	Wallet struct {
		StatusStr        string  `db:"status" structs:"status"`
		AvailableBalance float64 `db:"available_balance" structs:"available_balance"`
		LedgerBalance    float64 `db:"ledger_balance" structs:"ledger_balance"`
	}
)
