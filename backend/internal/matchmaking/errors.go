package matchmaking

import "dogwalk/pkg/apperr"

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

// errDogNotFound shares the dog domain's code: a dog that isn't the caller's
// or was removed reads the same everywhere.
func errDogNotFound() *apperr.Error {
	return apperr.NotFound("dog_not_found", "dog not found")
}

// errInvalidSchedule shares booking's code, since it's booking's rule.
func errInvalidSchedule(err error) *apperr.Error {
	return apperr.Validation("invalid_schedule", err.Error())
}
