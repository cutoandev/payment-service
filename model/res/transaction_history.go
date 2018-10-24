package res

type (
	TransactionHistory struct {
		Name               string  `json:"name" structs:"name"`
		CreatedAtStr       string  `json:"created_at" structs:"created_at"`
		ChangeValue        float64 `json:"change_value" structs:"change_value"`
		TransactionTypeStr string  `json:"transaction_type" structs:"transaction_type"`
	}
)
