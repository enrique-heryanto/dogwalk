package notification

import "dogwalk/pkg/apperr"

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}

func errUnsupportedPushService() *apperr.Error {
	return apperr.Validation("unsupported_push_service", "endpoint is not a supported push service")
}

func errSubscribeFailed(err error) *apperr.Error {
	return apperr.Internal("push_subscribe_failed", "could not save the push subscription", err)
}

func errUnsubscribeFailed(err error) *apperr.Error {
	return apperr.Internal("push_unsubscribe_failed", "could not remove the push subscription", err)
}
