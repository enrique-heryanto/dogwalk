package booking

import (
	"testing"
	"time"
)

func TestOwnerRefundLate(t *testing.T) {
	sched := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	confirmed := Booking{Status: StatusConfirmed, ScheduledAt: sched, DurationMinutes: 60, TotalPrice: 50_000}

	tests := []struct {
		name string
		b    Booking
		now  time.Time
		want int64
	}{
		{"before the late-cancel window", confirmed, sched.Add(-3 * time.Hour), 50_000},
		{"inside the late-cancel window", confirmed, sched.Add(-time.Hour), 25_000},
		{"after scheduled_at, not late yet", confirmed, sched.Add(lateAfter - time.Second), 25_000},
		{"late by the clock, not flagged yet", confirmed, sched.Add(lateAfter), 50_000},
		{"flagged late", Booking{Status: StatusConfirmed, ScheduledAt: sched, TotalPrice: 50_000, IsLate: true}, sched.Add(time.Minute), 50_000},
		{"pending, inside the window", Booking{Status: StatusPending, ScheduledAt: sched, DurationMinutes: 60, TotalPrice: 50_000}, sched.Add(-time.Hour), 50_000},
		{"owner reported missing, past late", Booking{Status: StatusConfirmed, ScheduledAt: sched, DurationMinutes: 60, TotalPrice: 50_000, OwnerMissingAt: &sched}, sched.Add(lateAfter + time.Hour), 25_000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ownerRefund(tt.b, tt.now); got != tt.want {
				t.Errorf("ownerRefund = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestIsLateOnlyWhileConfirmed(t *testing.T) {
	sched := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	started := Booking{Status: StatusInProgress, ScheduledAt: sched}
	if isLate(started, sched.Add(time.Hour)) {
		t.Error("an on-time walk still in progress past lateFrom counted as late")
	}
}

func TestShortWalkIsLateBySlotEnd(t *testing.T) {
	sched := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	b := Booking{Status: StatusConfirmed, ScheduledAt: sched, DurationMinutes: 10, TotalPrice: 50_000}
	if got := ownerRefund(b, sched.Add(10*time.Minute)); got != 50_000 {
		t.Errorf("owner refund once a 10-minute slot ended = %d, want full", got)
	}
}
