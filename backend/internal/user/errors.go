package user

import "dogwalk/pkg/apperr"

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

func errProfileNotFound() *apperr.Error {
	return apperr.NotFound("profile_not_found", "profile not found")
}

func errAvatarRequired() *apperr.Error {
	return apperr.Validation("avatar_required", "an avatar file is required")
}

func errAvatarEmpty() *apperr.Error {
	return apperr.Validation("avatar_empty", "the avatar file is empty")
}

func errAvatarTooLarge() *apperr.Error {
	return apperr.Validation("avatar_too_large", "avatar must be 5 MB or smaller")
}

func errAvatarUnsupportedType() *apperr.Error {
	return apperr.Validation("avatar_unsupported_type", "avatar must be a JPEG, PNG, or WebP image")
}
