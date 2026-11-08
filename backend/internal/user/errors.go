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

// errLocationInUse shares location_required's code: it's the same rule (a
// walker profile needs a location) hit from the other side.
func errLocationInUse() *apperr.Error {
	return apperr.Conflict("location_required", "you can't clear your location while you have a walker profile")
}

func errLocationIncomplete() *apperr.Error {
	return apperr.Validation("location_incomplete", "address, latitude and longitude must be set together")
}

func errWalkerProfileNotFound() *apperr.Error {
	return apperr.NotFound("walker_profile_not_found", "walker profile not found")
}

// errUserNotFound is GET /users/:id's 404, the same code the review domain
// uses for GET /users/:id/reviews.
func errUserNotFound() *apperr.Error {
	return apperr.NotFound("user_not_found", "user not found")
}
