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
