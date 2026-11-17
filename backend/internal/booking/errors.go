package booking

import (
	"errors"
	"fmt"

	"dogwalk/pkg/apperr"
)

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

// errBookingNotFound covers a missing id, someone else's booking, and (for a
// walker) a booking that was never paid, so the API never confirms that a
// booking id exists to someone who can't see it.
func errBookingNotFound() *apperr.Error {
	return apperr.NotFound("booking_not_found", "booking not found")
}

func errWalkerNotFound() *apperr.Error {
	return apperr.NotFound("walker_not_found", "walker not found")
}

// errDogNotFound shares the dog domain's code: a dog that isn't the caller's
// or was removed reads the same everywhere.
func errDogNotFound() *apperr.Error {
	return apperr.NotFound("dog_not_found", "dog not found")
}

func errSelfBooking() *apperr.Error {
	return apperr.Validation("self_booking", "you can't book a walk with yourself")
}

func errInvalidSchedule(err error) *apperr.Error {
	return apperr.Validation("invalid_schedule", err.Error())
}

func errPendingReview() *apperr.Error {
	return apperr.Conflict("pending_review", "finish your pending review first")
}

func errWalkerOutOfRange() *apperr.Error {
	return apperr.Conflict("walker_out_of_range", "this walker is too far from the pickup point")
}

func errWalkerNotAcceptingBookings() *apperr.Error {
	return apperr.Conflict("walker_not_accepting_bookings", "this walker isn't accepting bookings right now")
}

func errWalkerUnavailable() *apperr.Error {
	return apperr.Conflict("walker_unavailable", "this walker is no longer available for that time")
}

func errTooManyWaitingBookings() *apperr.Error {
	return apperr.Conflict("too_many_waiting_bookings", fmt.Sprintf("you have %d bookings awaiting payment or a walker's answer - wait for one to settle first", maxWaitingBookings))
}

func errDogAlreadyBooked() *apperr.Error {
	return apperr.Conflict("dog_already_booked", "this dog already has a walk booked at that time")
}

func errBookingNotPayable() *apperr.Error {
	return apperr.Conflict("booking_not_payable", "this booking is not awaiting payment")
}

func errPaymentWindowExpired() *apperr.Error {
	return apperr.Conflict("payment_window_expired", "the time to pay for this booking has passed")
}

func errBookingNotPending() *apperr.Error {
	return apperr.Conflict("booking_not_pending", "this booking is not awaiting a response")
}

func errAcceptanceWindowExpired() *apperr.Error {
	return apperr.Conflict("acceptance_window_expired", "the time to respond to this booking has passed")
}

func errBookingNotCancellable() *apperr.Error {
	return apperr.Conflict("booking_not_cancellable", "this booking can no longer be cancelled")
}

func errBookingNotStartable() *apperr.Error {
	return apperr.Conflict("booking_not_startable", "this walk can't be started")
}

func errTooEarlyToStart() *apperr.Error {
	return apperr.Conflict("too_early_to_start", "this walk can't be started yet")
}

func errBookingNotEndable() *apperr.Error {
	return apperr.Conflict("booking_not_endable", "this walk can't be ended")
}

// errEarlyEndReasonRequired is a walk ended before earlyEndRatio of its length
// with no reason. It depends on the stored started_at, so it's a conflict
// rather than a field validation error.
func errEarlyEndReasonRequired() *apperr.Error {
	return apperr.Conflict("early_end_reason_required", "say why you're ending this walk early")
}

// errCancellationReasonRequired is a walker cancelling without saying why. It
// depends on which side of the booking the caller is, so it's a conflict
// rather than a field validation error.
func errCancellationReasonRequired() *apperr.Error {
	return apperr.Conflict("cancellation_reason_required", "say why you're cancelling this walk")
}

func errInvalidStartCode() *apperr.Error {
	return apperr.Conflict("invalid_start_code", "that start code is incorrect")
}

func errStartCodeLocked() *apperr.Error {
	return apperr.Conflict("start_code_locked", "too many wrong start codes - this walk can no longer be started")
}

// resolve passes an *apperr.Error from inside a transaction through as is,
// and wraps anything else (a DB or commit failure) as an internal error with
// the given code.
func resolve(err error, code, message string) error {
	if appErr, ok := errors.AsType[*apperr.Error](err); ok {
		return appErr
	}
	return apperr.Internal(code, message, err)
}

func errStartWindowClosed() *apperr.Error {
	return apperr.Conflict("start_window_closed", "this walk's slot is over; it can no longer be started")
}

func errTooEarlyToReport() *apperr.Error {
	return apperr.Conflict("too_early_to_report", "you can report the owner missing from the walk's scheduled time")
}

func errReportWindowClosed() *apperr.Error {
	return apperr.Conflict("report_window_closed", "it's too late to report the owner missing for this walk")
}
