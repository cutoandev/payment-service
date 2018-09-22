package req

type (
	// WalletInfo is request data
	WalletInfo struct {
		UserID   string `json:"user_id" valid:"required,emoji,length(20|30)"`
		UserRole int    `json:"user_role" valid:"required"`
	}
)
