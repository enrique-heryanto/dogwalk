package booking

import "time"

// Walks nobody finished (ST08). Edit these to change the cutoffs; nothing
// else - including the app - hard-codes them. Each runs as a worker job, and
// the API checks the same clock where it matters, so neither waits on the
// other.
//
//   - No-show: a confirmed walk still not started when its slot ends
//     (noShowAt) is cancelled by the system (CancelNoShows): the owner is
//     refunded in full, the walker earns nothing. Start refuses from then on.
//   - Unfinished: a walk in progress endReminderAfter past its planned end
//     reminds the walker once (RemindUnended). One still running
//     autoEndFactor times its duration after starting is completed by the
//     system (AutoEnd), with no photo: the walker is paid as usual, less the
//     late penalty if it was late.
const (
	endReminderAfter = 15 * time.Minute
	autoEndFactor    = 2
)

// noShowAt is when a confirmed walk that hasn't started is cancelled: the
// end of its planned slot.
func noShowAt(b Booking) time.Time {
	return b.ScheduledAt.Add(time.Duration(b.DurationMinutes) * time.Minute)
}

// endReminderAt is when the walker is reminded to end a walk in progress.
// Zero until it has started.
func endReminderAt(b Booking) time.Time {
	if b.StartedAt == nil {
		return time.Time{}
	}
	return b.StartedAt.Add(time.Duration(b.DurationMinutes)*time.Minute + endReminderAfter)
}

// autoEndAt is when the system completes a walk in progress. Zero until it
// has started.
func autoEndAt(b Booking) time.Time {
	if b.StartedAt == nil {
		return time.Time{}
	}
	return b.StartedAt.Add(time.Duration(autoEndFactor*b.DurationMinutes) * time.Minute)
}
