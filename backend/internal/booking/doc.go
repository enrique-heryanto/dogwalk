// Package booking is the core context: booking requests and bookings
// (ST01, ST03-ST08, ST17, ST18).
//
// Tables: booking_requests, bookings, walker_penalties.
//
// A Request is the owner's ask to one walker. It is created awaiting_payment,
// becomes pending once paid (acceptance_deadline_at = paid_at + 20m), and on
// acceptance a Booking row is created. Rejection or a missed window sets
// rejected/expired and triggers a refund. A Booking moves
// confirmed -> in_progress (start_code verified, ST06) -> completed (ST07),
// or cancelled (ST05). Late detection (ST08) sets is_late and records a
// walker_penalty. State transitions are enforced in service.go, nowhere else.
//
// Consumer-declared interfaces, wired by internal/app:
//
//	PaymentProcessor  charge / refund a request            (payment)
//	ReviewGate        HasPendingReview(userID) blocks new requests/acceptance (review)
//	Notifier          booking lifecycle notifications      (notification)
//	DogReader         active dog lookup                    (dog)
//
// Worker entry points: ExpireUnpaid, ExpirePending, MarkLate, PurgeDeadRequests.
//
// Routes: POST /api/v1/requests, GET /api/v1/requests (incoming for walkers,
// outgoing for owners), POST /api/v1/requests/:id/{accept,reject,cancel},
// GET /api/v1/bookings, POST /api/v1/bookings/:id/{start,end,cancel},
// GET /api/v1/history.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package booking
