package user

import "dogwalk/pkg/apperr"

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

func errProfileNotFound() *apperr.Error {
	return apperr.NotFound("profile_not_found", "profile not found")
}
