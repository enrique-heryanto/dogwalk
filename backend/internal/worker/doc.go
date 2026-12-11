// Package worker is the scheduler and job registry run by cmd/worker.
//
// Jobs are thin: each one calls a single service method and logs the result.
// Deadline arithmetic lives in the domain and reads time through pkg/clock.
//
//	expire_unpaid_bookings   every 1m   booking.Service.ExpireUnpaid    -> close checkout, payment_expired
//	expire_pending_bookings  every 1m   booking.Service.ExpirePending   -> expired, refund, notify owner (ST04)
//	detect_late_walks        every 1m   booking.Service.MarkLate        -> is_late, notify both sides (ST08)
//	cancel_no_show_walks     every 1m   booking.Service.CancelNoShows   -> walker no-show (slot ended): full refund;
//	                                                                       owner no-show (reported, deadline passed): full refund
//	remind_unended_walks     every 1m   booking.Service.RemindUnended   -> still in progress 15m past planned end: remind walker once
//	auto_end_walks           every 1m   booking.Service.AutoEnd         -> still in progress at 2x duration: completed by the system
//	retention_cleanup        daily      booking.Service.PurgeDeadBookings -> hard-delete terminal rows > 90 days
//
// Built: every job but retention_cleanup, which comes with its feature
// (registered in internal/app.Jobs). Each job runs with a per-run timeout
// and never overlaps itself.
package worker
