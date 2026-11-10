// Package earning is the walker earnings ledger: what each walk paid the
// walker, after the platform's fee. It isn't a payout - the money stays with
// the platform until a payout method exists - but it's what one would pay out.
//
// Table: walker_earnings, at most one row per booking.
//
// booking records an earning, in its own transaction, when it pays the
// walker (it declares booking.Earnings, which Service satisfies):
//
//	RecordWalk               a completed walk: its price (an early end included)
//	RecordLateCancellation   the owner cancelled inside the late window: the
//	                         part of the price the owner didn't get back
//	RecordOwnerNoShow        the owner never handed over the dog after the
//	                         walker reported them missing: the same share
//
// Either way the walker earns gross minus platformFeePercent of it. A late
// walk (ST08) that still happened also loses latePenaltyPercent of what's
// left (penalty_amount); RecordWalk returns it so booking can refund it to
// the owner. A walker cancelling, or an owner cancelling a late walk, earns
// nothing, so nothing is recorded.
//
// Routes: GET /api/v1/earnings - the caller's earnings and their total. Any
// account can call it; one that never walked gets an empty list.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package earning
