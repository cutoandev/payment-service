package model

import (
	"payment-service/model/enum"
	"time"
)

type (
	// TransactionHistory is table in DB
	TransactionHistory struct {
		ID               string     `db:"id" structs:"id"`
		WalletID         string     `db:"wallet_id" structs:"wallet_id"`
		ShipperID        *string    `db:"shipper_id" structs:"shipper_id"`
		DriverID         *string    `db:"driver_id" structs:"driver_id"`
		OrderID          *string    `db:"order_id" structs:"order_id"`
		ReceiptID        *string    `db:"receipt_id" structs:"receipt_id"`
		AvailableBalance float64    `db:"available_balance" structs:"available_balance"`
		LedgerBalance    float64    `db:"ledger_balance" structs:"ledger_balance"`
		ChangeValue      float64    `db:"change_value" structs:"change_value"`
		TransactionType  int        `db:"transaction_type" structs:"transaction_type"`
		Description      string     `db:"description" structs:"description"`
		Payer            string     `db:"payer" structs:"payer"`
		Payee            string     `db:"payee" structs:"payee"`
		RequestInfo      string     `db:"request_info" structs:"request_info"`
		Documents        []string   `db:"documents" structs:"documents"`
		CreatedAt        *time.Time `db:"created_at" structs:"created_at"`
	}
)

// ------- copier -------
func (ts TransactionHistory) TransactionTypeStr() string {
	return enum.GetTransactionStatusEnumByInt(ts.TransactionType).String()
}
