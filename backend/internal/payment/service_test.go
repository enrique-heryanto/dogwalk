package payment

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeRepo embeds Repository so only the methods a test touches need bodies;
// any other call panics, which is what a test wants.
type fakeRepo struct {
	Repository
	live     Payment
	liveErr  error
	refunded []int64 // amounts passed to MarkRefunded
	created  []Task  // CreateTask calls: PaymentID, Kind, Amount

	claimed  []Task
	finished []int64
	retried  map[int64]time.Duration
	failed   []int64
	expired  []int64 // MarkExpired calls
}

func (r *fakeRepo) FindLive(context.Context, int64) (Payment, error) { return r.live, r.liveErr }

func (r *fakeRepo) MarkRefunded(_ context.Context, _, amount int64, _ time.Time) (bool, error) {
	r.refunded = append(r.refunded, amount)
	return true, nil
}

func (r *fakeRepo) CreateTask(_ context.Context, paymentID int64, kind string, amount *int64) error {
	r.created = append(r.created, Task{PaymentID: paymentID, Kind: kind, Amount: amount})
	return nil
}

func (r *fakeRepo) ClaimTasks(context.Context, int, time.Duration) ([]Task, error) {
	return r.claimed, nil
}
func (r *fakeRepo) FinishTask(_ context.Context, id int64) error {
	r.finished = append(r.finished, id)
	return nil
}
func (r *fakeRepo) RetryTask(_ context.Context, id int64, delay time.Duration, _ string) error {
	if r.retried == nil {
		r.retried = map[int64]time.Duration{}
	}
	r.retried[id] = delay
	return nil
}
func (r *fakeRepo) FailTask(_ context.Context, id int64, _ string) error {
	r.failed = append(r.failed, id)
	return nil
}
func (r *fakeRepo) MarkExpired(_ context.Context, id int64) error {
	r.expired = append(r.expired, id)
	return nil
}

type fakeProvider struct {
	Provider
	err     error
	expired bool // ExpireCheckout's answer
	refunds []RefundParams
}

func (p *fakeProvider) Name() string { return "fake" }

func (p *fakeProvider) Refund(_ context.Context, rp RefundParams) error {
	p.refunds = append(p.refunds, rp)
	return p.err
}

func (p *fakeProvider) ExpireCheckout(context.Context, string) (bool, error) { return p.expired, p.err }

func TestRefund(t *testing.T) {
	paid := Payment{ID: 7, BookingID: 1, Provider: "fake", CheckoutRef: "cs_1", Amount: 50_000, Status: StatusPaid}
	withStatus := func(s string) Payment { p := paid; p.Status = s; return p }

	tests := []struct {
		name       string
		live       Payment
		liveErr    error
		amount     int64
		wantErr    bool
		wantRefund int64 // 0: nothing may be recorded or queued
	}{
		{"full refund", paid, nil, 50_000, false, 50_000},
		{"partial refund", paid, nil, 25_000, false, 25_000},
		{"already refunded", withStatus(StatusRefunded), nil, 50_000, true, 0},
		{"still pending", withStatus(StatusPending), nil, 50_000, true, 0},
		{"no payment", Payment{}, ErrPaymentNotFound, 50_000, true, 0},
		{"more than was paid", paid, nil, 50_001, true, 0},
		{"zero amount", paid, nil, 0, true, 0},
		{"unknown provider", func() Payment { p := paid; p.Provider = "gone"; return p }(), nil, 50_000, true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{live: tt.live, liveErr: tt.liveErr}
			prov := &fakeProvider{}
			s := NewService(repo, "http://app", prov)

			err := s.Refund(context.Background(), 1, tt.amount, time.Now())
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			// Never inside the caller's transaction: RunTasks sends it.
			if len(prov.refunds) != 0 {
				t.Fatalf("provider called inside the transaction: %+v", prov.refunds)
			}
			if tt.wantRefund == 0 {
				if len(repo.created) != 0 || len(repo.refunded) != 0 {
					t.Fatalf("refund recorded: tasks %+v, repo %v", repo.created, repo.refunded)
				}
				return
			}
			if len(repo.refunded) != 1 || repo.refunded[0] != tt.wantRefund {
				t.Errorf("repo refunded = %v, want [%d]", repo.refunded, tt.wantRefund)
			}
			if len(repo.created) != 1 || repo.created[0].Kind != TaskRefund ||
				repo.created[0].PaymentID != 7 || *repo.created[0].Amount != tt.wantRefund {
				t.Errorf("tasks = %+v, want one refund of %d for payment 7", repo.created, tt.wantRefund)
			}
		})
	}
}

func TestCancelCheckout(t *testing.T) {
	pending := Payment{ID: 7, BookingID: 1, Provider: "fake", Status: StatusPending}
	tests := []struct {
		name     string
		live     Payment
		liveErr  error
		wantTask bool
	}{
		{"open checkout", pending, nil, true},
		{"already paid", Payment{ID: 7, Status: StatusPaid}, nil, false},
		{"no payment", Payment{}, ErrPaymentNotFound, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{live: tt.live, liveErr: tt.liveErr}
			s := NewService(repo, "http://app", &fakeProvider{})

			if err := s.CancelCheckout(context.Background(), 1); err != nil {
				t.Fatalf("err = %v", err)
			}
			if got := len(repo.created) == 1 && repo.created[0].Kind == TaskExpireCheckout; got != tt.wantTask {
				t.Errorf("tasks = %+v, want expire task %v", repo.created, tt.wantTask)
			}
			// The attempt stays pending until the worker closes the checkout.
			if len(repo.expired) != 0 {
				t.Errorf("marked expired inside the transaction")
			}
		})
	}
}

func TestRunTasks(t *testing.T) {
	amount := int64(50_000)
	refund := Task{ID: 1, PaymentID: 7, Kind: TaskRefund, Amount: &amount, Attempts: 1, Provider: "fake"}
	expire := Task{ID: 1, PaymentID: 7, Kind: TaskExpireCheckout, Attempts: 1, Provider: "fake"}
	withAttempts := func(tk Task, n int) Task { tk.Attempts = n; return tk }

	tests := []struct {
		name         string
		task         Task
		providerErr  error
		expired      bool
		wantSent     int
		wantFinished bool
		wantRetry    time.Duration // 0: not retried
		wantFailed   bool
		wantExpired  bool // MarkExpired called
	}{
		{"refund sent", refund, nil, false, 1, true, 0, false, false},
		{"refund fails", refund, errors.New("stripe down"), false, 0, false, 2 * time.Minute, false, false},
		{"refund fails late", withAttempts(refund, 9), errors.New("stripe down"), false, 0, false, time.Hour, false, false},
		{"refund gives up", withAttempts(refund, taskMaxAttempts), errors.New("stripe down"), false, 0, false, 0, true, false},
		{"unknown provider", func() Task { tk := refund; tk.Provider = "gone"; return tk }(), nil, false, 0, false, 2 * time.Minute, false, false},
		{"checkout closed", expire, nil, true, 1, true, 0, false, true},
		{"checkout already paid", expire, nil, false, 1, true, 0, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{claimed: []Task{tt.task}}
			prov := &fakeProvider{err: tt.providerErr, expired: tt.expired}
			s := NewService(repo, "http://app", prov)

			sent, err := s.RunTasks(context.Background())
			if sent != tt.wantSent || (err != nil) == (tt.wantSent == 1) {
				t.Fatalf("sent = %d, err = %v; want %d sent", sent, err, tt.wantSent)
			}
			if got := len(repo.finished) == 1; got != tt.wantFinished {
				t.Errorf("finished = %v, want %v", repo.finished, tt.wantFinished)
			}
			if repo.retried[1] != tt.wantRetry {
				t.Errorf("retry delay = %v, want %v", repo.retried[1], tt.wantRetry)
			}
			if got := len(repo.failed) == 1; got != tt.wantFailed {
				t.Errorf("failed = %v, want %v", repo.failed, tt.wantFailed)
			}
			if got := len(repo.expired) == 1; got != tt.wantExpired {
				t.Errorf("MarkExpired calls = %v, want %v", repo.expired, tt.wantExpired)
			}
			if tt.task.Kind == TaskRefund && len(prov.refunds) == 1 && prov.refunds[0].IdempotencyKey != "refund-payment-7" {
				t.Errorf("idempotency key = %q", prov.refunds[0].IdempotencyKey)
			}
		})
	}
}
