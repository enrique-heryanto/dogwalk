// Package review holds post-walk reviews (ST11, ST12).
//
// Tables: reviews, one per (booking_id, reviewer_id), and dog_reviews, one
// per booking. The owner reviews the walker; the walker reviews the owner
// and, in the same submission, the dog. A review is mandatory: once a side
// has submitted, its flag on the booking (bookings.owner_reviewed_at /
// walker_reviewed_at, written by this package) is set, and HasPendingReview
// reports whether a user still has a completed booking with their flag
// unset. booking uses it (as booking.ReviewGate) to block owners from
// booking and walkers from accepting.
//
// Routes: POST /api/v1/bookings/:id/reviews, GET /api/v1/users/:id/reviews,
// GET /api/v1/dogs/:id/reviews.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package review
