package payment

import "time"

// Status values for payments.status.
const (
	StatusPending  = "pending"  // checkout open, not paid yet
	StatusPaid     = "paid"     // provider confirmed the payment
	StatusExpired  = "expired"  // checkout closed unpaid
	StatusRefunded = "refunded" // paid, then refunded
)

// Payment is a payments row: one checkout attempt for a booking. Amount is
// in whole rupiah.
type Payment struct {
	ID          int64      `db:"id"`
	BookingID   int64      `db:"booking_id"`
	Provider    string     `db:"provider"`
	CheckoutRef string     `db:"checkout_ref"`
	PaymentRef  *string    `db:"payment_ref"`
	CheckoutURL string     `db:"checkout_url"`
	Amount      int64      `db:"amount"`
	Currency    string     `db:"currency"`
	Status      string     `db:"status"`
	PaidAt      *time.Time `db:"paid_at"`
	RefundedAt  *time.Time `db:"refunded_at"`
	// RefundedAmount is how much went back, in whole rupiah: all of Amount,
	// or part of it (a late cancellation). Nil until refunded.
	RefundedAmount *int64    `db:"refunded_amount"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

type NewPayment struct {
	BookingID   int64
	Provider    string
	CheckoutRef string
	CheckoutURL string
	Amount      int64
	Currency    string
	Status      string
}

// Task kinds and statuses for payment_tasks (the outbox).
const (
	TaskRefund         = "refund"
	TaskExpireCheckout = "expire_checkout"

	TaskPending = "pending"
	TaskDone    = "done"
	TaskFailed  = "failed"
)

// Task is a claimed payment_tasks row: a provider call owed after commit,
// with what the provider needs from its payment.
type Task struct {
	ID          int64   `db:"id"`
	PaymentID   int64   `db:"payment_id"`
	Kind        string  `db:"kind"`
	Amount      *int64  `db:"amount"`
	Attempts    int     `db:"attempts"`
	BookingID   int64   `db:"booking_id"`
	Provider    string  `db:"provider"`
	CheckoutRef string  `db:"checkout_ref"`
	PaymentRef  *string `db:"payment_ref"`
}
