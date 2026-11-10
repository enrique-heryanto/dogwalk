package booking

import "time"

// Late walks (ST08). Edit lateAfter to change when a walk counts as late;
// nothing else - including the app - hard-codes it.
//
//   - A confirmed walk the walker hasn't started (start code entered) by
//     lateAfter past scheduled_at is late: is_late is set, and both sides are
//     told (MarkLate, every minute; Start and Cancel also check the clock, so
//     neither waits on the job).
//   - The owner then chooses. Cancelling refunds them in full and earns the
//     walker nothing (ownerRefund). Waiting, the walker may still start; when
//     the walk ends, the walker loses a share of their earning (the rate lives
//     in internal/earning), refunded to the owner (End).
//   - is_late stays set once the walk starts: it's the record that the walk
//     was late.
const lateAfter = 15 * time.Minute

// lateFrom is when a confirmed walk that hasn't started becomes late.
func lateFrom(b Booking) time.Time {
	return b.ScheduledAt.Add(lateAfter)
}

// isLate reports whether b is late as of now: already flagged, or confirmed
// (not started) and past lateFrom.
func isLate(b Booking, now time.Time) bool {
	return b.IsLate || (b.Status == StatusConfirmed && !now.Before(lateFrom(b)))
}
