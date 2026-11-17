package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"dogwalk/pkg/apperr"
)

// startRepo holds one booking. Methods Start doesn't use panic via the nil
// embedded interface.
type startRepo struct {
	Repository
	b Booking
}

func (r *startRepo) GetForUpdate(_ context.Context, _ Party, _, _ int64) (Booking, error) {
	return r.b, nil
}

func (r *startRepo) UpdateState(_ context.Context, b Booking) (time.Time, error) {
	r.b = b
	return time.Time{}, nil
}

// rollbackTx restores the booking when fn fails, like a real rollback.
type rollbackTx struct{ repo *startRepo }

func (t rollbackTx) WithTx(ctx context.Context, fn func(context.Context) error) error {
	saved := t.repo.b
	if err := fn(ctx); err != nil {
		t.repo.b = saved
		return err
	}
	return nil
}

func TestStartLocksAfterMaxFailures(t *testing.T) {
	sched := time.Date(2026, 11, 17, 9, 0, 0, 0, time.UTC)
	code := "123456"
	repo := &startRepo{b: Booking{ID: 1, Status: StatusConfirmed, ScheduledAt: sched, DurationMinutes: 60, StartCode: &code}}
	s := NewService(Deps{
		Repo: repo, Tx: rollbackTx{repo}, Publisher: nopNotify{}, Notifier: nopNotify{},
		Clock: fixedClock(sched),
	})
	start := func(c string) error {
		_, err := s.Start(context.Background(), StartParams{WalkerID: 2, BookingID: 1, StartCode: c})
		return err
	}
	errCode := func(err error) string {
		if e, ok := errors.AsType[*apperr.Error](err); ok {
			return e.Code
		}
		return ""
	}

	for i := 1; i <= maxStartFailures; i++ {
		if got := errCode(start("000000")); got != "invalid_start_code" {
			t.Fatalf("wrong try %d: got %q", i, got)
		}
		if repo.b.StartFailures != i {
			t.Fatalf("wrong try %d: start_failures = %d, not committed", i, repo.b.StartFailures)
		}
	}
	if got := errCode(start(code)); got != "start_code_locked" {
		t.Fatalf("right code after %d wrong: got %q", maxStartFailures, got)
	}
	if repo.b.Status != StatusConfirmed {
		t.Fatalf("status = %s, want still confirmed", repo.b.Status)
	}

	repo.b.StartFailures = maxStartFailures - 1
	if err := start(code); err != nil {
		t.Fatalf("right code on the last try: %v", err)
	}
	if repo.b.Status != StatusInProgress {
		t.Fatalf("status = %s, want in_progress", repo.b.Status)
	}
}
