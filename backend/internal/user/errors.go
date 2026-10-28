package user

import "dogwalk/pkg/apperr"

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

func errProfileNotFound() *apperr.Error {
	return apperr.NotFound("profile_not_found", "profile not found")
}

func errWalkerProfileExists() *apperr.Error {
	return apperr.Conflict("walker_profile_exists", "you already have a walker profile")
}

func errLocationRequired() *apperr.Error {
	return apperr.Conflict("location_required", "set your location before creating a walker profile")
}

func errWalkerProfileNotFound() *apperr.Error {
	return apperr.NotFound("walker_profile_not_found", "walker profile not found")
}
