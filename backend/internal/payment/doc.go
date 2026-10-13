// Package payment records simulated payments for bookings.
//
// Table: payments, one per booking. There are no routes: booking calls
// Charge from its own POST /api/v1/bookings/:id/pay, inside the transaction
// that moves the booking to pending, and the row is created there directly as
// paid (the method is only known at that point). Refund marks it refunded
// when the walker rejects, the acceptance window lapses, or the owner cancels
// a paid booking. Both join the caller's transaction via postgres.Ext.
//
// The Gateway is an interface with a simulated implementation (every charge
// and refund succeeds) so a real provider can be added without changing
// booking.
//
// Files: model.go, repository.go, service.go, gateway.go.
package payment
