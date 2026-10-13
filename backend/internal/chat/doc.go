// Package chat is the per-booking message thread (ST09, ST10).
//
// Table: messages, scoped to a booking so the thread spans pending through
// the finished walk.
//
// Transport is full-duplex WebSocket through internal/realtime:
//
//	inbound  chat.send  {booking_id, body?, image_url?}  -> persist, then push chat.message to both parties and chat.ack {ref} to the sender
//	inbound  chat.read  {booking_id}
//	outbound chat.error {ref, code} on validation/authorization failure
//
// Images are uploaded first over REST (POST /api/v1/chat/uploads, multipart,
// stored via internal/platform/storage) and referenced by image_url in
// chat.send. Sender must be the owner or walker of the booking and the
// booking must be pending, confirmed or in_progress; the check uses a
// consumer-declared ParticipantChecker satisfied by booking.
//
// Routes: GET /api/v1/bookings/:id/messages (history), POST /api/v1/chat/uploads.
//
// Files: model.go, repository.go, service.go, handler.go, ws.go, dto.go, errors.go.
package chat
