package imageupload

import (
	"errors"
	"fmt"
	"net/http"

	"dogwalk/pkg/apperr"
)

// Both resolvers prefix their codes with field (the multipart form field, e.g.
// "avatar" -> "avatar_empty"), so every endpoint accepting an image reports
// the same failure with the same code.

// ResolveFormFileError separates the three ways reading the file part can
// fail: the body was too big (maxBytes is the limit middleware.MaxBodySize
// enforced), the part is missing, or the form itself is unparseable.
func ResolveFormFileError(field string, maxBytes int64, err error) *apperr.Error {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return apperr.Validation(field+"_too_large", fmt.Sprintf("%s must be %d MB or smaller", field, maxBytes>>20))
	}
	if errors.Is(err, http.ErrMissingFile) {
		return apperr.Validation(field+"_required", fmt.Sprintf("the %s file is required", field))
	}
	return apperr.Malformed("malformed_request", "request body is not a valid multipart form")
}

// ResolveError maps an error from Prepare. A bad upload is a validation error;
// anything else is the server's fault.
func ResolveError(field string, err error) *apperr.Error {
	switch {
	case errors.Is(err, ErrEmpty):
		return apperr.Validation(field+"_empty", fmt.Sprintf("the %s file is empty", field))
	case errors.Is(err, ErrUnsupportedType):
		return apperr.Validation(field+"_unsupported_type", fmt.Sprintf("%s must be a JPEG, PNG, or WebP image", field))
	case errors.Is(err, ErrRead):
		return apperr.Internal(field+"_read_failed", "could not read the uploaded file", err)
	default:
		return apperr.Internal(field+"_store_failed", fmt.Sprintf("could not save the %s", field), err)
	}
}
