// Package payment records simulated payments for booking requests.
//
// Table: payments. A row is created pending when the owner reaches the
// payment screen; Pay marks it paid (which booking uses to flip the request
// to pending), Fail marks it failed after the payment window, Refund marks it
// refunded when the walker rejects or the acceptance window lapses.
//
// The gateway is an interface with a simulated implementation so a real
// provider can be added without changing booking.
//
// Routes: POST /api/v1/requests/:id/pay.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package payment
