package payment

import "time"

// Status values for payments.status.
const (
	StatusPaid     = "paid"
	StatusRefunded = "refunded"
)

type NewPayment struct {
	BookingID int64
	Method    string
	Amount    float64
	Status    string
	PaidAt    time.Time
}

// Refunded is what the gateway needs to send a refund back.
type Refunded struct {
	Amount float64 `db:"amount"`
	Method string  `db:"method"`
}
