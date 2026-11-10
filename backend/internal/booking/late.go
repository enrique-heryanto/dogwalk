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
//   - A walker who reports the owner missing before lateFrom is never late
//     (timeouts.go): the delay is the owner's.
const lateAfter = 15 * time.Minute

// lateFrom is when a confirmed walk that hasn't started becomes late:
// lateAfter past scheduled_at, or when its slot ends (noShowAt) if that's
// sooner - a walk shorter than lateAfter is late by then at the latest.
func lateFrom(b Booking) time.Time {
	late := b.ScheduledAt.Add(lateAfter)
	if end := noShowAt(b); end.Before(late) {
		return end
	}
	return late
}

// isLate reports whether b is late as of now: already flagged, or confirmed
// (not started) and past lateFrom. A walk whose walker reported the owner
// missing in time (timeouts.go) is never late: the wait is the owner's.
func isLate(b Booking, now time.Time) bool {
	if b.IsLate {
		return true
	}
	return b.Status == StatusConfirmed && b.OwnerMissingAt == nil && !now.Before(lateFrom(b))
}
