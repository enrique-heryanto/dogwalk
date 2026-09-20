// Package review holds post-walk reviews (ST11, ST12).
//
// Table: reviews, one per (booking_id, reviewer_id). Owners review walkers,
// walkers review owners and their dog. A review is mandatory: HasPendingReview
// reports whether a user has a completed booking without their review, and
// booking uses it (as booking.ReviewGate) to block new requests for owners
// and incoming requests for walkers. AverageRating feeds user profiles and
// matchmaking.
//
// Routes: POST /api/v1/bookings/:id/reviews, GET /api/v1/users/:id/reviews.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package review
