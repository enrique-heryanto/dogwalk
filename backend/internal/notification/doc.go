// Package notification persists and pushes in-app notifications (ST15).
//
// Table: notifications. Notify(userID, type, message, requestID) inserts a
// row and publishes notification.new through realtime.Publisher so connected
// clients see it immediately; offline users read it later over REST.
// Types: booking_request (fires only once the request is paid), booking_accepted,
// booking_rejected, request_expired, walk_started, walk_late, walk_completed.
//
// Routes: GET /api/v1/notifications, POST /api/v1/notifications/:id/read.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go.
package notification
