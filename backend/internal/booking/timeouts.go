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
//   - Owner no-show: a walker at pickup can report the owner missing, from
//     scheduled_at until the walk would be late (ReportOwnerMissing). The walk
//     then can't be late, and the owner has ownerWait to hand over the start
//     code, capped at the slot end (ownerDeadline). If they don't, the system
//     cancels it with a full refund and the walker earns nothing: the report
//     is only their word, so paying for it would invite false ones.
//   - Unfinished: a walk in progress endReminderAfter past its planned end
//     reminds the walker once (RemindUnended). One still running
//     autoEndFactor times its duration after starting is completed by the
//     system (AutoEnd), with no photo: the walker is paid as usual, less the
//     late penalty if it was late.
const (
	ownerWait        = 15 * time.Minute
	endReminderAfter = 15 * time.Minute
	autoEndFactor    = 2
)

// noShowAt is when a confirmed walk that hasn't started is cancelled: the
// end of its planned slot.
func noShowAt(b Booking) time.Time {
	return b.ScheduledAt.Add(time.Duration(b.DurationMinutes) * time.Minute)
}

// ownerDeadline is when the owner must have handed over the start code after
// the walker reported them missing: ownerWait later, but never past the slot
// end. Zero if not reported.
func ownerDeadline(b Booking) time.Time {
	if b.OwnerMissingAt == nil {
		return time.Time{}
	}
	deadline := b.OwnerMissingAt.Add(ownerWait)
	if end := noShowAt(b); end.Before(deadline) {
		return end
	}
	return deadline
}

// startClosesAt is when a confirmed walk can no longer be started and is
// cancelled as a no-show: the owner's deadline if the walker reported them
// missing, else the slot end.
func startClosesAt(b Booking) time.Time {
	if b.OwnerMissingAt != nil {
		return ownerDeadline(b)
	}
	return noShowAt(b)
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
