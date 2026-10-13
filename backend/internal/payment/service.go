package payment

import (
	"context"
	"time"

	"dogwalk/pkg/apperr"
)

type Repository interface {
	Create(ctx context.Context, p NewPayment) error
	// MarkRefunded flips the booking's paid payment to refunded, or reports
	// ErrPaymentNotFound if there is no paid payment for it.
	MarkRefunded(ctx context.Context, bookingID int64) (Refunded, error)
}

// Gateway is the payment provider. A real one replaces SimulatedGateway
// without touching booking.
type Gateway interface {
	Charge(ctx context.Context, amount float64, method string) error
	Refund(ctx context.Context, amount float64, method string) error
}

type Service struct {
	repo    Repository
	gateway Gateway
}

func NewService(repo Repository, gateway Gateway) *Service {
	return &Service{repo: repo, gateway: gateway}
}

// Charge takes the payment for a booking and records it as paid.
// Positional args rather than a params struct: booking calls this through its
// own PaymentProcessor interface, and a struct declared here couldn't appear
// in that interface without booking importing this package.
func (s *Service) Charge(ctx context.Context, bookingID int64, amount float64, method string, paidAt time.Time) error {
	if err := s.gateway.Charge(ctx, amount, method); err != nil {
		return apperr.Wrap(apperr.KindConflict, "payment_declined", "the payment was declined", err)
	}

	err := s.repo.Create(ctx, NewPayment{
		BookingID: bookingID,
		Method:    method,
		Amount:    amount,
		Status:    StatusPaid,
		PaidAt:    paidAt,
	})
	if err != nil {
		return apperr.Internal("payment_record_failed", "could not record the payment", err)
	}

	return nil
}

// Refund marks the booking's payment refunded, then sends the money back.
// The row is updated first because it runs inside the caller's transaction:
// if the gateway then fails, returning the error rolls the row back too.
func (s *Service) Refund(ctx context.Context, bookingID int64) error {
	p, err := s.repo.MarkRefunded(ctx, bookingID)
	if err != nil {
		return apperr.Internal("refund_record_failed", "could not record the refund", err)
	}

	if err := s.gateway.Refund(ctx, p.Amount, p.Method); err != nil {
		return apperr.Internal("refund_failed", "could not refund the payment", err)
	}

	return nil
}
