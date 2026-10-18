// Package payment runs hosted-checkout payments for bookings.
//
// Table: payments, one row per checkout attempt (a booking can have several,
// but at most one open or paid at a time). Amounts are whole rupiah.
//
// Flow: booking's POST /api/v1/bookings (and /bookings/:id/pay) calls
// StartCheckout, which reuses the booking's open checkout or creates one with
// the active Provider and returns its hosted URL. The owner pays on the
// provider's page; the provider then calls
// POST /api/v1/webhooks/payments/:provider - payment owns only that prefix,
// so other domains' webhooks live beside it. The handler verifies the
// signature (HandleWebhook) and hands a paid event to booking through the
// PaymentConfirmer interface; booking calls back MarkPaid inside its own
// transaction and decides whether the payment still counts, refunding it
// (Refund) if not. CancelCheckout closes an open checkout when a booking is
// cancelled or its payment window lapses.
//
// Providers: Provider is the strategy interface; StripeProvider (Stripe
// Checkout via stripe-go) is the only one today. Locally it talks to the
// Vercel Labs `emulate` Stripe fake (STRIPE_API_BASE), which has no refunds
// API, so refunds are simulated there (STRIPE_SIMULATE_REFUNDS).
//
// Webhooks are acknowledged with 200 once handled or deliberately ignored
// (unknown checkout, irrelevant event type); 400 for a bad signature; 5xx
// makes the provider retry. Repeats are harmless: MarkPaid only moves a
// pending attempt.
//
// Files: model.go, repository.go, service.go, handler.go, stripe.go, errors.go.
package payment
