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
// Sending: Notify (booking.Notifier, chat.Notifier; called from either
// process) lists the user's subscriptions and enqueues one asynq task
// (TaskPushSend) per subscription, so a retry never re-sends to a browser that
// already got it. cmd/worker runs ProcessPush, which reloads the row (skips
// it if it's gone or now belongs to another user), signs with the VAPID key
// pair, encrypts to the browser's keys and POSTs to the endpoint:
//
//	2xx                  done
//	404 / 410            subscription expired: row deleted, done
//	429 / 5xx / network  retried (up to pushMaxRetry, never past pushTTL)
//	other 4xx            our request is wrong: logged, not retried
//
// Everything is best-effort: the booking or message is already saved, and a
// push only points at it. Payload: Message {title, body, url, tag}, shown by
// the frontend's public/sw.js; the title comes from the kind (titles), url
// links the booking or the chat thread.
//
// Routes (authed):
//
//	POST   /api/v1/push-subscriptions  body = PushSubscription.toJSON()  -> 204
//	DELETE /api/v1/push-subscriptions  body = {"endpoint": ...}          -> 204 (idempotent; call on logout)
//	GET    /api/v1/push/vapid-public-key                                 -> {"public_key": ...}, subscribe()'s applicationServerKey
package notification
