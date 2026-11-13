package chat

import (
	"testing"
	"time"
)

func TestChatOpen(t *testing.T) {
	at := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		b    Booking
		now  time.Time
		want bool
	}{
		{"pending", Booking{Status: statusPending}, at, true},
		{"confirmed", Booking{Status: statusConfirmed}, at, true},
		{"in progress", Booking{Status: statusInProgress}, at, true},
		{"completed, inside the hour", Booking{Status: statusCompleted, EndedAt: &at}, at.Add(chatOpenAfter - time.Second), true},
		{"completed, hour over", Booking{Status: statusCompleted, EndedAt: &at}, at.Add(chatOpenAfter), false},
		{"paid then cancelled, inside the hour", Booking{Status: statusCancelled, PaidAt: &at, CancelledAt: &at}, at.Add(time.Minute), true},
		{"paid then cancelled, hour over", Booking{Status: statusCancelled, PaidAt: &at, CancelledAt: &at}, at.Add(chatOpenAfter), false},
		{"cancelled before paying", Booking{Status: statusCancelled, CancelledAt: &at}, at, false},
		{"awaiting payment", Booking{Status: "awaiting_payment"}, at, false},
		{"rejected", Booking{Status: "rejected"}, at, false},
		{"expired", Booking{Status: "expired"}, at, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := chatOpen(tt.b, tt.now); got != tt.want {
				t.Errorf("chatOpen = %v, want %v", got, tt.want)
			}
		})
	}
}
