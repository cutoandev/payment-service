package bus

import (
	"time"
)

// PaymentBUS uses for BUS
type PaymentBUS struct {
	CtxTimeout time.Duration
	Locale     string
}

// SetLocate set locate from request
func (bus *PaymentBUS) SetLocate(locate string) {
	bus.Locale = locate
}
