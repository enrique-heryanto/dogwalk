// Package chat is the per-booking message thread (ST09, ST10).
//
// Table: messages, scoped to a booking so the thread spans pending through
// the finished walk.
//
// Sending is plain REST; the new message is persisted, then pushed as a
// chat.message event to the booking's owner_id and walker_id (and nobody
// else) through a consumer-declared Publisher satisfied by
// internal/realtime. A failed push is logged, not returned: the message is
// already saved and clients catch up when they refetch.
//
// Images are uploaded first over REST (POST /api/v1/chat/uploads, multipart,
// stored via internal/platform/storage) and referenced by image_url in the
// send. Sender must be the owner or walker of the booking and the
// booking must be pending, confirmed or in_progress; the check uses a
// consumer-declared ParticipantChecker satisfied by booking.
//
// Routes: GET /api/v1/bookings/:id/messages (history), POST /api/v1/chat/uploads.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package chat
