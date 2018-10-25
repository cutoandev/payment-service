package res

type (
	TransactionHistory struct {
		Name               string  `json:"name" structs:"name"`
		CreatedAtStr       string  `json:"created_at" structs:"created_at"`
		ChangeValue        float64 `json:"change_value" structs:"change_value"`
		TransactionTypeStr string  `json:"transaction_type" structs:"transaction_type"`
	}

	TopupTransactionHistory struct {
		PayeeID      string   `json:"payee_id" structs:"payee_id"`
		PayerID      string   `json:"payer_id" structs:"payer_id"`
		PayerName    string   `json:"payer_name" structs:"payer_name"`
		Documents    []string `json:"documents" structs:"documents"`
		ChangeValue  float64  `json:"change_value" structs:"change_value"`
		CreatedAtStr string   `json:"created_at" structs:"created_at"`
	}
)
