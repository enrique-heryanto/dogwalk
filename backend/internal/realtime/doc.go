// Package realtime is the WebSocket hub used by chat and notification.
//
// Endpoint: GET /ws?token=<jwt> (browsers cannot set headers on upgrade).
// The Hub tracks map[userID][]*Client so a user with several tabs receives
// every push. One Hub per process.
//
// Envelope for both directions:
//
//	{"type": "chat.send", "ref": "<client id>", "payload": {...}}
//
// Inbound types (client -> server) are dispatched to handlers registered by
// domains via Hub.Handle(type, fn): chat.send, chat.read, ping.
// Outbound types (server -> client): chat.message, chat.ack, chat.error,
// notification.new, booking.status_changed, pong.
//
// Domains never import the Hub type; they depend on
//
//	type Publisher interface { Publish(ctx, userID int64, typ string, payload any) error }
//
// which the Hub implements and internal/app injects.
package realtime
