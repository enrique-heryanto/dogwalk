package review

import (
	"errors"

	"dogwalk/pkg/apperr"
)

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

// errBookingNotFound covers a missing id and a booking the caller isn't a
// party to, so the API never confirms that a booking id exists to someone
// who can't see it.
func errBookingNotFound() *apperr.Error {
	return apperr.NotFound("booking_not_found", "booking not found")
}

func errUserNotFound() *apperr.Error {
	return apperr.NotFound("user_not_found", "user not found")
}

func errDogNotFound() *apperr.Error {
	return apperr.NotFound("dog_not_found", "dog not found")
}

func errBookingNotCompleted() *apperr.Error {
	return apperr.Conflict("booking_not_completed", "only a completed walk can be reviewed")
}

func errReviewAlreadySubmitted() *apperr.Error {
	return apperr.Conflict("review_already_submitted", "you already reviewed this walk")
}

// errDogReviewRequired and errDogReviewNotAllowed are conflicts, not
// validation errors: whether dog belongs in the body depends on the caller's
// side of the booking, which takes a DB lookup to know.
func errDogReviewRequired() *apperr.Error {
	return apperr.Conflict("dog_review_required", "a walker's review must include a review of the dog")
}

func errDogReviewNotAllowed() *apperr.Error {
	return apperr.Conflict("dog_review_not_allowed", "only the walker reviews the dog")
}

func errListFailed(err error) *apperr.Error {
	return apperr.Internal("review_list_failed", "could not load reviews", err)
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
