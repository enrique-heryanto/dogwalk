package booking

import "time"

// Cancellation policy (ST05). Edit these two to change it; nothing else -
// including the app - hard-codes them. The API reports their effect on each
// booking (free_cancellation_until, late_cancellation_refund), so clients
// never duplicate the numbers.
//
//   - The owner cancelling before the walker answers (pending) is refunded in
//     full; an unpaid booking has nothing to refund.
//   - The owner cancelling a confirmed walk is refunded in full until
//     lateCancelWindow before scheduled_at, and lateCancelRefundPercent of the
//     price inside it - the walker held that slot and turned other walks down.
//     The part the owner doesn't get back is the walker's earning
//     (internal/earning, less the platform fee).
//   - Once the walk is late (late.go: the walker hasn't started it by
//     lateAfter past scheduled_at), the owner cancelling is refunded in full
//     again, and the walker earns nothing.
//   - The walker cancelling a confirmed walk always refunds the owner in full,
//     and must say why.
const (
	lateCancelWindow        = 2 * time.Hour
	lateCancelRefundPercent = 50
)

// Sides of a booking, as stored in bookings.cancelled_by and ended_by (the
// same values as reviews.reviewee_role). sideSystem is neither: the worker
// acting on a walk nobody finished (timeouts.go).
const (
	sidePetOwner = "pet-owner"
	sideWalker   = "walker"
	sideSystem   = "system"
)

// freeCancellationUntil is when the owner's full refund on a confirmed walk
// ends.
func freeCancellationUntil(b Booking) time.Time {
	return b.ScheduledAt.Add(-lateCancelWindow)
}

// lateCancellationRefund is what the owner gets back cancelling a confirmed
// walk inside the window, in whole rupiah. Integer math, rounded down: money
// is never a float.
func lateCancellationRefund(b Booking) int64 {
	return b.TotalPrice * lateCancelRefundPercent / 100
}

// ownerRefund is what the owner gets back cancelling a paid booking at now.
func ownerRefund(b Booking, now time.Time) int64 {
	if isLate(b, now) {
		return b.TotalPrice
	}
	if b.Status == StatusConfirmed && !now.Before(freeCancellationUntil(b)) {
		return lateCancellationRefund(b)
	}
	return b.TotalPrice
}
