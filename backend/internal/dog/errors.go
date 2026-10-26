package dog

import "dogwalk/pkg/apperr"

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

// errDogNotFound covers a missing id, another owner's dog, and a soft-deleted
// dog alike, so the API never confirms that someone else's dog id exists.
func errDogNotFound() *apperr.Error {
	return apperr.NotFound("dog_not_found", "dog not found")
}

func errInvalidBirthDate() *apperr.Error {
	return apperr.Validation("invalid_birth_date", "birth_date cannot be in the future")
}
