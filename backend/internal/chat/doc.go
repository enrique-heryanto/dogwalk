// Package chat is the per-booking message thread (ST09, ST10).
//
// Table: messages, scoped to a booking. Its two parties, owner_id and
// walker_id, are the only people in the thread, so a message's recipient is
// whichever of them didn't send it; read_at is NULL until they read it.
//
// A chat is open while the booking is pending, confirmed or in_progress,
// and for an hour (chatOpenAfter) after the walk ends or a paid booking is
// cancelled; then it's read-only. Bookings are read directly from the
// bookings table, like review does.
//
// Sending is plain REST, multipart: text, one photo (stored via
// internal/platform/storage under chat-photos/), or both. The message is
// persisted, then pushed as a chat.message event to the booking's owner_id
// and walker_id (and nobody else) through a consumer-declared Publisher
// satisfied by internal/realtime. A failed push is logged, not returned:
// the message is already saved and clients catch up when they refetch. The
// recipient (not the sender) also gets a push notification through a
// consumer-declared Notifier satisfied by internal/notification.
//
// GET /chats lists the caller's open chats, latest activity (last message,
// else when the booking was paid) first, with the counterpart, the dog, the
// latest message and the caller's unread count. Keyset-paged on
// (activity_at, booking_id) like GET /bookings/past.
//
// GET /chats/unread is the total of those unread counts, for the Chat tab
// badge.
//
// GET /bookings/:id/messages pages one thread, newest first, keyset on the
// message id. Either party can read it, also after the chat has closed.
//
// POST /bookings/:id/messages/read {up_to} marks the other party's unread
// messages with id <= up_to as read in one UPDATE: reading the newest
// message implies reading everything before it, so the client sends only
// that one id. When it marks any, both parties get a chat.read event
// {booking_id, reader_id, up_to, read_at}, like chat.message: the sender for
// their read ticks, the reader for their other tabs' unread counts.
//
// Routes: POST /api/v1/bookings/:id/messages, GET /api/v1/bookings/:id/messages,
// POST /api/v1/bookings/:id/messages/read, GET /api/v1/chats,
// GET /api/v1/chats/unread.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package chat
