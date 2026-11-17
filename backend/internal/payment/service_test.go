package payment

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeRepo embeds Repository so only the methods Refund touches need bodies;
// any other call panics, which is what a test wants.
type fakeRepo struct {
	Repository
	live     Payment
	liveErr  error
	refunded []int64 // amounts passed to MarkRefunded
}

func (r *fakeRepo) FindLive(context.Context, int64) (Payment, error) { return r.live, r.liveErr }

func (r *fakeRepo) MarkRefunded(_ context.Context, _, amount int64, _ time.Time) (bool, error) {
	r.refunded = append(r.refunded, amount)
	return true, nil
}

type fakeProvider struct {
	Provider
	err     error
	refunds []RefundParams
}

func (p *fakeProvider) Name() string { return "fake" }

func (p *fakeProvider) Refund(_ context.Context, rp RefundParams) error {
	p.refunds = append(p.refunds, rp)
	return p.err
}

func TestRefund(t *testing.T) {
	paid := Payment{ID: 7, BookingID: 1, Provider: "fake", CheckoutRef: "cs_1", Amount: 50_000, Status: StatusPaid}
	withStatus := func(s string) Payment { p := paid; p.Status = s; return p }

	tests := []struct {
		name        string
		live        Payment
		liveErr     error
		providerErr error
		amount      int64
		wantErr     bool
		wantRefund  int64 // 0: the provider must not be called
	}{
		{"full refund", paid, nil, nil, 50_000, false, 50_000},
		{"partial refund", paid, nil, nil, 25_000, false, 25_000},
		{"already refunded", withStatus(StatusRefunded), nil, nil, 50_000, true, 0},
		{"still pending", withStatus(StatusPending), nil, nil, 50_000, true, 0},
		{"no payment", Payment{}, ErrPaymentNotFound, nil, 50_000, true, 0},
		{"more than was paid", paid, nil, nil, 50_001, true, 0},
		{"zero amount", paid, nil, nil, 0, true, 0},
		{"unknown provider", func() Payment { p := paid; p.Provider = "gone"; return p }(), nil, nil, 50_000, true, 0},
		{"provider fails", paid, nil, errors.New("stripe down"), 50_000, true, 50_000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{live: tt.live, liveErr: tt.liveErr}
			prov := &fakeProvider{err: tt.providerErr}
			s := NewService(repo, "http://app", prov)

			err := s.Refund(context.Background(), 1, tt.amount, time.Now())
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantRefund == 0 {
				if len(prov.refunds) != 0 || len(repo.refunded) != 0 {
					t.Fatalf("refund sent: provider %v, repo %v", prov.refunds, repo.refunded)
				}
				return
			}
			if len(prov.refunds) != 1 || prov.refunds[0].Amount != tt.wantRefund {
				t.Fatalf("provider refunds = %+v, want one of %d", prov.refunds, tt.wantRefund)
			}
			if prov.refunds[0].IdempotencyKey != "refund-payment-7" {
				t.Errorf("idempotency key = %q", prov.refunds[0].IdempotencyKey)
			}
			if len(repo.refunded) != 1 || repo.refunded[0] != tt.wantRefund {
				t.Errorf("repo refunded = %v, want [%d]", repo.refunded, tt.wantRefund)
			}
		})
	}
}
