// Package worker is the scheduler and job registry run by cmd/worker.
//
// Jobs are thin: each one calls a single service method and logs the result.
// Deadline arithmetic lives in the domain and reads time through pkg/clock.
//
//	expire_unpaid_bookings   every 1m   booking.Service.ExpireUnpaid    -> payment_expired (no payment row yet)
//	expire_pending_bookings  every 1m   booking.Service.ExpirePending   -> expired, refund, notify owner (ST04)
//	detect_late_walks        every 1m   booking.Service.MarkLate        -> is_late, notify owner (ST08)
//	retention_cleanup        daily      booking.Service.PurgeDeadBookings -> hard-delete terminal rows > 90 days
//
// Each job runs with a per-run timeout and never overlaps itself.
package worker
