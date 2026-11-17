// Package realtime pushes server events to browsers over Server-Sent Events.
//
// Endpoint: GET /api/v1/events (authed by the access_token cookie, like every
// other route). One stream per user carries every event type; the browser
// opens it once (EventSource) and routes events by name. Sending is plain
// REST: chat posts a message over HTTP and the server pushes it out here.
//
// Each SSE frame is "event: <type>" plus "data: <json>". Types so far:
// chat.message, chat.read, booking.changed (any change to a paid booking,
// to its owner and walker).
//
// There's no replay (no SSE ids / Last-Event-ID). On every (re)connect the
// client revalidates its data over REST, which also covers events dropped
// while it was offline or too slow (see hub.deliver).
//
// Pieces:
//
//	hub          in-process fan-out: userID -> open connections on this process
//	RedisBroker  Publish -> Redis channel -> every API process's hub
//	Handler      SSE transport; depends only on the Subscriber interface
//
// Redis carries events between processes (API replicas, and cmd/worker if it
// ever publishes). Swapping it out (an in-memory broker for a single
// process, NATS, Postgres LISTEN/NOTIFY) means a new struct with the same
// Publish and Subscribe methods that reuses hub: an in-memory one is just
// Publish calling hub.deliver directly. A WebSocket transport would be a
// second handler on the same Subscriber.
//
// Publishers decide recipients; realtime knows nothing about bookings. Chat
// publishes a message only to its booking's owner_id and walker_id. Domains
// depend on their own consumer-declared interface:
//
//	type Publisher interface { Publish(ctx context.Context, userID int64, typ string, data any) error }
//
// which RedisBroker satisfies and internal/app injects.
package realtime
