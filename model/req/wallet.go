package req

type (
	WalletInfo struct {
		UserID   string `json:"user_id" valid:"required,emoji,length(20|30)"`
		UserRole string `json:"user_role" valid:"required,emoji"`
	}

	TopupInfo struct {
		UserID      string   `json:"user_id" valid:"required,emoji,length(20|30)"`
		UserRole    int      `json:"user_role" valid:"required"`
		Money       float64  `json:"money" valid:"required,range(1000|9000000000)"`
		Description string   `json:"description" valid:"required"`
		Documents   []string `json:"documents" valid:"required"`
	}
)
