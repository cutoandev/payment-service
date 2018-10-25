package service

type (
	// Shippers is list of shipper JSON from user-service
	Shippers struct {
		Status  int    `json:"status,omitempty"`
		Message string `json:"message,omitempty"`
		Data    struct {
			Shippers []ShipperInfo `json:"shippers" structs:"shippers"`
		} `json:"data"`
	}

	// ShipperInfo stores shipper detail
	ShipperInfo struct {
		ID                  string `json:"id"`
		Name                string `json:"name"`
		Phone               string `json:"phone"`
		CountryCode         string `json:"country_code"`
		AvatarURL           string `json:"avatar_url"`
		Status              string `json:"status"`
		VerifyCompanyStatus string `json:"verify_company_status"`
		TaxCode             string `json:"taxcode"`
		CompanyName         string `json:"company_name"`
	}
)
