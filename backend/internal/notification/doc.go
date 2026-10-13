// Package notification persists and pushes in-app notifications (ST15).
//
// Table: notifications. Notify(userID, type, message, bookingID) inserts a
// row and publishes notification.new through realtime.Publisher so connected
// clients see it immediately; offline users read it later over REST.
// Types: booking_request (to the walker, fires only once the booking is paid),
// booking_accepted, booking_rejected, booking_expired, booking_cancelled,
// walk_started, walk_late, walk_completed.
//
// service.go is currently a stub that only logs; the table and push come later.
//
// Routes: GET /api/v1/notifications, POST /api/v1/notifications/:id/read.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go.
package notification
