package booking

import (
	"testing"
	"time"
)

func TestTimeoutCutoffs(t *testing.T) {
	sched := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	started := sched.Add(20 * time.Minute)
	b := Booking{ScheduledAt: sched, DurationMinutes: 60, StartedAt: &started}

	if got, want := noShowAt(b), sched.Add(60*time.Minute); !got.Equal(want) {
		t.Errorf("noShowAt = %v, want %v", got, want)
	}
	if got, want := endReminderAt(b), started.Add(75*time.Minute); !got.Equal(want) {
		t.Errorf("endReminderAt = %v, want %v", got, want)
	}
	if got, want := autoEndAt(b), started.Add(120*time.Minute); !got.Equal(want) {
		t.Errorf("autoEndAt = %v, want %v", got, want)
	}

	b.StartedAt = nil
	if !endReminderAt(b).IsZero() || !autoEndAt(b).IsZero() {
		t.Error("unstarted walk has an end reminder or auto-end time")
	}
}

func TestOwnerMissing(t *testing.T) {
	sched := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { t := sched.Add(d); return &t }

	long := Booking{Status: StatusConfirmed, ScheduledAt: sched, DurationMinutes: 60, TotalPrice: 50_000}
	if got, want := startClosesAt(long), sched.Add(60*time.Minute); !got.Equal(want) {
		t.Errorf("unreported startClosesAt = %v, want slot end %v", got, want)
	}

	reported := long
	reported.OwnerMissingAt = at(5 * time.Minute)
	if got, want := startClosesAt(reported), sched.Add(20*time.Minute); !got.Equal(want) {
		t.Errorf("reported startClosesAt = %v, want report + 15m %v", got, want)
	}
	if isLate(reported, sched.Add(18*time.Minute)) {
		t.Error("a walk reported owner-missing counted as late")
	}
	if got := ownerRefund(reported, sched.Add(10*time.Minute)); got != 25_000 {
		t.Errorf("owner cancelling during the wait gets %d, want the 50%% share", got)
	}

	short := Booking{Status: StatusConfirmed, ScheduledAt: sched, DurationMinutes: 10, OwnerMissingAt: at(8 * time.Minute)}
	if got, want := startClosesAt(short), sched.Add(10*time.Minute); !got.Equal(want) {
		t.Errorf("short walk startClosesAt = %v, want capped at slot end %v", got, want)
	}

	if !ownerDeadline(long).IsZero() {
		t.Error("unreported walk has an owner deadline")
	}
}
