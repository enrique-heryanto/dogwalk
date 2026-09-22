package httpx

import (
	"errors"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"dogwalk/pkg/apperr"
)

func init() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}

	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name, _, _ := strings.Cut(fld.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
}

type FieldError struct {
	Field string `json:"field"`
	Code  string `json:"code"`
	Param string `json:"param,omitempty"`
}

// ResolveBindError distinguishes a malformed request body (bad JSON, wrong
// field types) from field-level validation failures (missing/invalid
// values), so callers can report each with its own error code and details.
func ResolveBindError(err error) *apperr.Error {
	if validationErrs, ok := errors.AsType[validator.ValidationErrors](err); ok {
		fields := make([]FieldError, 0, len(validationErrs))
		for _, fe := range validationErrs {
			fields = append(fields, FieldError{
				Field: fe.Field(),
				Code:  fe.Tag(),
				Param: fe.Param(),
			})
		}
		return apperr.Validation("validation_failed", "some fields are invalid").WithDetails(fields)
	}

	return apperr.Malformed("malformed_request", "request body is malformed")
}
