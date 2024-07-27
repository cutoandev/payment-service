package model

import (
  cmContext "gitlab.com/greensys1/common/context"
  "gitlab.com/greensys1/common/log"
  timeUtil "gitlab.com/greensys1/common/time"
  "encoding/json"
  "time"
)

type (
  // TransactionHistory is table in DB
  TransactionHistory struct {
    ID               string     `db:"id" structs:"id"`
    WalletID         *string    `db:"wallet_id" structs:"wallet_id"`
    ShipperID        *string    `db:"shipper_id" structs:"shipper_id"`
    DriverID         *string    `db:"driver_id" structs:"driver_id"`
    OrderID          *string    `db:"order_id" structs:"order_id"`
    ReceiptID        *string    `db:"receipt_id" structs:"receipt_id"`
    PaymentType      *string    `db:"payment_type" structs:"payment_type"`
    AvailableBalance float64    `db:"available_balance" structs:"available_balance"`
    LedgerBalance    float64    `db:"ledger_balance" structs:"ledger_balance"`
    ChangeValue      float64    `db:"change_value" structs:"change_value"`
    TransactionType  string     `db:"transaction_type" structs:"transaction_type"`
    Description      string     `db:"description" structs:"description"`
    Payer            string     `db:"payer" structs:"payer"`
    Payee            string     `db:"payee" structs:"payee"`
    RequestInfo      string     `db:"request_info" structs:"request_info"`
    Documents        string     `db:"documents" structs:"documents"`
    CreatedAt        *time.Time `db:"created_at" structs:"created_at"`
  }

  // TopupTransactionHistory is customize which using for storing result from DB
  TopupTransactionHistory struct {
    PayeeID      string     `db:"payee_id" structs:"payee_id"`
    PayerID      string     `db:"payer_id" structs:"payer_id"`
    PayerName    *string    `db:"payer_name" structs:"payer_name"`
    DocumentsStr string     `db:"documents" structs:"documents"`
    Description  string     `db:"description" structs:"description"`
    ChangeValue  float64    `db:"change_value" structs:"change_value"`
    CreatedAt    *time.Time `db:"created_at" structs:"created_at"`
  }

  DocumentList struct {
    List []string `json:"documents,omitempty" structs:"documents,omitempty"`
  }
)

// ------- copier -------
func (ts TransactionHistory) CreatedAtStr() string {
  if ts.CreatedAt != nil {
    createdAt, _ := timeUtil.ParseTimeLoc(ts.CreatedAt)
    return createdAt.Format(time.RFC3339)
  }
  return ""
}

func (ts TopupTransactionHistory) Documents(c *cmContext.CustomContext) []string {
  temp := DocumentList{}
  err := json.Unmarshal([]byte(ts.DocumentsStr), &temp)
  if err != nil {
    log.ErrorfCtx(c, "Fail! ParseOtherFeeListStr. Data: %s . Error: %+v", ts.DocumentsStr, err)
    return []string{}
  }
  return temp.List
}

func (ts TopupTransactionHistory) CreatedAtStr() string {
  if ts.CreatedAt != nil {
    createdAt, _ := timeUtil.ParseTimeLoc(ts.CreatedAt)
    return createdAt.Format(time.RFC3339)
  }
  return ""
}
