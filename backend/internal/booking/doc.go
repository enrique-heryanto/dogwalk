// Package booking is the core context: one booking per walk, from the owner
// tapping "Book" to the walk ending (ST01, ST03-ST08, ST17, ST18).
//
// Table: bookings.
//
// A Booking is the owner's ask to one walker and, once accepted, the walk
// itself - a single row with a single status:
//
//	awaiting_payment -> pending -> confirmed -> in_progress -> completed
//
// It is created awaiting_payment (price: a flat walkPrice, whole rupiah)
// and becomes pending once the payment provider confirms payment through its
// webhook (ConfirmPayment; acceptance_deadline_at = paid_at + 20m). The walker accepting moves it to
// confirmed and issues the start code; rejection or a missed window sets
// rejected/expired and triggers a refund, and an unpaid one lapses to
// payment_expired. Confirmed moves to in_progress (start_code verified, ST06)
// -> completed (ST07), or cancelled (ST05) by either side under the policy in
// cancellation.go (owner: full refund until 2h before, 50% inside; walker:
// reason required, owner refunded in full). A confirmed walk not started by
// 15 minutes past scheduled_at is late (ST08, late.go): is_late is set, the
// owner may cancel for a full refund, and a late walk that still happens
// costs the walker a share of their earning, refunded to the owner. Walks
// nobody finishes are closed by the system (timeouts.go): one still not
// started when its slot ends is cancelled (cancelled_by "system", full
// refund); one never ended is reminded once, then completed (ended_by
// "system", no photo, normal pay) at twice its duration after starting. A
// walker at pickup whose owner hasn't shown can tap "I'm here, owner isn't"
// (owner-missing) from scheduled_at until they'd be late: the walk can't be
// late from then, and if the owner doesn't hand over the code within 15
// minutes (capped at the slot end) it's cancelled by the system with a full
// refund. The walker earns nothing for it: the report is their word alone.
// State transitions are enforced in service.go, nowhere else.
//
// Consumer-declared interfaces, wired by internal/app:
//
//	PaymentProcessor  checkout, mark paid, refund, close   (payment)
//	ReviewGate        HasPendingReview(userID) blocks booking/accepting (review)
//	Notifier          booking lifecycle notifications      (notification)
//	TxRunner          one transaction across repositories  (platform/postgres)
//	PhotoStore        end-of-walk photos                   (platform/storage)
//	Earnings          walker earnings ledger: a completed walk (less a
//	                  late walk's penalty), or the kept share of a late
//	                  cancellation or an owner no-show         (earning)
//
// Payment window: the walker is held for 30 minutes plus a 2-minute grace
// for payments already made but not yet confirmed. A payment confirmed after
// that, or after the owner cancelled, is refunded automatically.
//
// Worker entry points: ExpireUnpaid, ExpirePending, MarkLate, CancelNoShows,
// RemindUnended, AutoEnd (built, one transaction per booking);
// PurgeDeadBookings (not yet).
//
// Double-booking: the hold on a walker's slot is the booking's status
// (awaiting_payment / pending inside their deadline, or confirmed /
// in_progress). Creating a booking row-locks the walker for the length of
// that transaction only, so two simultaneous bookings can't both see the slot
// as free.
//
// Routes: POST /api/v1/bookings (owner), GET /api/v1/bookings and
// GET /api/v1/bookings/:id (owners see what they booked, walkers what was
// sent to them once paid; start_code is only ever shown to the owner),
// POST /api/v1/bookings/:id/pay (owner),
// POST /api/v1/bookings/:id/{accept,reject,start,owner-missing,end} (walker),
// POST /api/v1/bookings/:id/cancel (either side, optional {"reason"}). Create opens the
// checkout after the booking commits and returns its URL (null if that
// failed); /pay returns the same URL again while it's open, for resuming or
// retrying. Neither changes the booking; the webhook does. Payment owns the webhook route.
// /start takes {"start_code"}, opens 15 minutes before scheduled_at and
// closes when the slot ends, or at the owner's deadline once reported
// missing (start_window_closed). After maxStartFailures wrong codes it
// refuses for good (start_code_locked). /owner-missing takes no body; reporting
// twice is a no-op (too_early_to_report before scheduled_at,
// report_window_closed once the walk is late).
// /end is multipart: a required "photo" (stored under UPLOAD_DIR/walk-photos)
// and an early_end_reason. The walker can end any time after starting; a walk
// under 80% of duration_minutes comes back ended_early (derived, not stored),
// and needs the reason (early_end_reason_required otherwise). A full-length
// walk needs none, and one sent is dropped.
// There's no separate history route: GET /api/v1/bookings already returns
// every booking from both sides (unpaginated), which the frontend's /history
// page sorts. Add one only if that list needs paging.
//
// Files: model.go, repository.go, service.go, cancellation.go (the ST05
// policy), late.go and timeouts.go (the ST08 policy), handler.go, dto.go,
// errors.go.
package booking
