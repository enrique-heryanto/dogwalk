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
// target is the struct that was bound (e.g. the &req passed to
// ShouldBindJSON) — needed to translate cross-field params (see resolveParam).
func ResolveBindError(target any, err error) *apperr.Error {
	if validationErrs, ok := errors.AsType[validator.ValidationErrors](err); ok {
		t := reflect.TypeOf(target)
		for t != nil && t.Kind() == reflect.Pointer {
			t = t.Elem()
		}

		fields := make([]FieldError, 0, len(validationErrs))
		for _, fe := range validationErrs {
			fields = append(fields, FieldError{
				Field: fieldPath(fe),
				Code:  fe.Tag(),
				Param: resolveParam(t, fe.Param()),
			})
		}
		return apperr.Validation("validation_failed", "some fields are invalid").WithDetails(fields)
	}

	return apperr.Malformed("malformed_request", "request body is malformed")
}

// fieldPath is the failing field's JSON path from the request root, e.g.
// "rating" or "dog.rating". Field() alone drops the parents, which would make
// a nested object's field indistinguishable from a top-level one of the same
// name. The namespace's first segment is the root struct's Go type name.
func fieldPath(fe validator.FieldError) string {
	if _, path, ok := strings.Cut(fe.Namespace(), "."); ok {
		return path
	}
	return fe.Field()
}

// resolveParam translates a validator param that names a sibling struct field
// (e.g. "Password" from a `eqfield=Password` tag) to that field's JSON name.
// validator.FieldError.Param() is never translated by RegisterTagNameFunc —
// unlike Field(), it always reports the raw Go field name — so this has to be
// done by hand. Params that aren't field names (e.g. "72" from `max=72`) don't
// match any field and are returned unchanged.
func resolveParam(t reflect.Type, param string) string {
	if t == nil || param == "" {
		return param
	}

	sf, ok := t.FieldByName(param)
	if !ok {
		return param
	}

	name, _, _ := strings.Cut(sf.Tag.Get("json"), ",")
	if name == "" || name == "-" {
		return param
	}

	return name
}
