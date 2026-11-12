package earning

import "dogwalk/pkg/apperr"

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

func errReadFailed(err error) *apperr.Error {
	return apperr.Internal("earnings_read_failed", "could not load your earnings", err)
}
