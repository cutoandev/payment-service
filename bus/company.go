package bus

// CompanyBUSI defines interface business of company
type CompanyBUSI interface {
	SetLocate(locate string)
}

// NewCompanyBUS init BUS for company
func NewCompanyBUS(comBUS PaymentBUS) CompanyBUSI {
	return &comBUS
}

