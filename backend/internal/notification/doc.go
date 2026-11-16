// Package notification sends Web Push notifications (ST15) to a user's
// browsers, even with the app closed. There's no in-app notification list:
// the real state lives in bookings and messages, and a push only tells the
// user to go look.
//
// Table: push_subscriptions, one row per browser or device, keyed by the
// push service endpoint the browser got from pushManager.subscribe().
// Registering an endpoint that already exists moves it to the caller, so a
// shared browser follows whoever enabled notifications last.
//
// Endpoints are restricted to known push service hosts (see
// isPushServiceEndpoint): the push worker POSTs to every stored endpoint, so
// an arbitrary URL would be an SSRF hole.
//
// Notify is still a stub that only logs; sending (VAPID, asynq worker) comes
// next. Types: booking_request (to the walker, fires only once the booking is
// paid), booking_accepted, booking_rejected, booking_expired,
// booking_cancelled, walk_started, walk_late, walk_completed.
//
// Routes (authed):
//
//	POST   /api/v1/push-subscriptions  body = PushSubscription.toJSON()  -> 204
//	DELETE /api/v1/push-subscriptions  body = {"endpoint": ...}          -> 204 (idempotent; call on logout)
//	GET    /api/v1/push/vapid-public-key                                 -> {"public_key": ...}, subscribe()'s applicationServerKey
package notification
