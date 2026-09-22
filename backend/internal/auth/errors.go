package auth

import "dogwalk/pkg/apperr"

func errInvalidCredentials() *apperr.Error {
	return apperr.Unauthorized("invalid_credentials", "email or password is incorrect")
}
