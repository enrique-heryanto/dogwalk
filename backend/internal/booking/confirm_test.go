package booking

import (
	"context"
	"testing"
	"time"
)

// The fakes embed their interface so only the methods ConfirmPayment touches
// need bodies; anything else panics.
type confirmRepo struct {
	Repository
	b       Booking
	updated []Booking
}

func (r *confirmRepo) GetForUpdateByID(context.Context, int64) (Booking, error) { return r.b, nil }

func (r *confirmRepo) UpdateState(_ context.Context, b Booking) (time.Time, error) {
	r.updated = append(r.updated, b)
	return time.Now(), nil
}

type confirmPayments struct {
	PaymentProcessor
	changed bool
	refunds []int64
}

func (p *confirmPayments) MarkPaid(context.Context, int64, time.Time) (bool, error) {
	return p.changed, nil
}

func (p *confirmPayments) Refund(_ context.Context, _, amount int64, _ time.Time) error {
	p.refunds = append(p.refunds, amount)
	return nil
}

type inlineTx struct{}

func (inlineTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type nopNotify struct{}

func (nopNotify) Notify(context.Context, int64, string, string, int64) {}
func (nopNotify) Publish(context.Context, int64, string, any) error    { return nil }

type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

func TestConfirmPayment(t *testing.T) {
	deadline := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	awaiting := Booking{ID: 1, Status: StatusAwaitingPayment, PaymentDeadlineAt: deadline, TotalPrice: 50_000}
	cancelled := awaiting
	cancelled.Status = StatusCancelled

	tests := []struct {
		name        string
		b           Booking
		now         time.Time
		repeat      bool // MarkPaid reports the payment was already applied
		wantStatus  string
		wantRefund  int64 // 0: no refund
		wantUpdates int
	}{
		{"paid in time", awaiting, deadline.Add(-time.Minute), false, StatusPending, 0, 1},
		{"paid inside the grace period", awaiting, deadline.Add(paymentConfirmGrace - time.Second), false, StatusPending, 0, 1},
		{"paid after the grace period", awaiting, deadline.Add(paymentConfirmGrace), false, StatusAwaitingPayment, 50_000, 1},
		{"paid after the owner cancelled", cancelled, deadline.Add(-time.Minute), false, StatusCancelled, 50_000, 1},
		{"repeated webhook", cancelled, deadline.Add(-time.Minute), true, "", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &confirmRepo{b: tt.b}
			pay := &confirmPayments{changed: !tt.repeat}
			s := NewService(Deps{
				Repo: repo, Tx: inlineTx{}, Payments: pay,
				Notifier: nopNotify{}, Publisher: nopNotify{}, Clock: fixedClock(tt.now),
			})

			if err := s.ConfirmPayment(context.Background(), 1, 9); err != nil {
				t.Fatalf("ConfirmPayment: %v", err)
			}
			if len(repo.updated) != tt.wantUpdates {
				t.Fatalf("updates = %d, want %d", len(repo.updated), tt.wantUpdates)
			}
			if tt.wantRefund == 0 {
				if len(pay.refunds) != 0 {
					t.Fatalf("refunded %v, want none", pay.refunds)
				}
			} else if len(pay.refunds) != 1 || pay.refunds[0] != tt.wantRefund {
				t.Fatalf("refunds = %v, want [%d]", pay.refunds, tt.wantRefund)
			}
			if tt.wantUpdates == 0 {
				return
			}
			got := repo.updated[0]
			if got.Status != tt.wantStatus {
				t.Errorf("status = %s, want %s", got.Status, tt.wantStatus)
			}
			if tt.wantRefund != 0 && (got.RefundAmount == nil || *got.RefundAmount != tt.wantRefund) {
				t.Errorf("refund_amount = %v, want %d", got.RefundAmount, tt.wantRefund)
			}
			if tt.wantStatus == StatusPending {
				if got.PaidAt == nil || got.AcceptanceDeadlineAt == nil || !got.AcceptanceDeadlineAt.Equal(tt.now.Add(acceptanceWindow)) {
					t.Errorf("paid_at %v, acceptance deadline %v", got.PaidAt, got.AcceptanceDeadlineAt)
				}
			}
		})
	}
}

func (p *confirmPayments) CancelCheckout(context.Context, int64) error { return nil }

// A payment confirmed after the hold lapsed is refunded while the booking is
// still awaiting_payment; the owner cancelling it then must keep that refund.
func TestCancelKeepsLatePaymentRefund(t *testing.T) {
	refunded := int64(50_000)
	b := Booking{ID: 1, OwnerID: 7, Status: StatusAwaitingPayment, TotalPrice: refunded, RefundAmount: &refunded}
	repo := &confirmRepo{b: b}
	s := NewService(Deps{
		Repo: repo, Tx: inlineTx{}, Payments: &confirmPayments{},
		Notifier: nopNotify{}, Publisher: nopNotify{}, Clock: fixedClock(time.Now()),
	})

	got, err := s.Cancel(context.Background(), CancelParams{UserID: 7, BookingID: 1})
	if err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if got.Status != StatusCancelled || got.RefundAmount == nil || *got.RefundAmount != refunded {
		t.Errorf("status %s, refund_amount %v; want cancelled, %d", got.Status, got.RefundAmount, refunded)
	}
}
