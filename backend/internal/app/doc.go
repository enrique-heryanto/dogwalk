// Package app is the composition root.
//
// Wire builds every layer in dependency order (repositories -> services ->
// handlers), satisfies the cross-domain interfaces each domain declares
// (e.g. review.Service is passed as booking.ReviewGate, payment.Service as
// booking.PaymentProcessor, notification.Service as booking.Notifier), and
// registers REST routes, WebSocket message handlers and worker jobs.
//
// This is the only package allowed to import every domain. Domains never
// import each other's concrete types; they only see interfaces wired here.
// WireServices is the subset used by cmd/worker (no handlers, no hub).
package app
