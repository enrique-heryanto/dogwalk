package payment

import "dogwalk/pkg/apperr"

func errProviderNotFound() *apperr.Error {
	return apperr.NotFound("payment_provider_not_found", "payment provider not found")
}

// errInvalidSignature rejects a webhook whose signature doesn't verify: it
// either didn't come from the provider or was altered on the way.
func errInvalidSignature() *apperr.Error {
	return apperr.Malformed("invalid_signature", "webhook signature is invalid")
}

func errAlreadyPaid() *apperr.Error {
	return apperr.Conflict("payment_already_made", "this booking has already been paid")
}
