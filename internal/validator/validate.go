// Package validator: shared struct validation (go-playground/validator).

package validator

import (
	"net/http"

	v10 "github.com/go-playground/validator/v10"
)

var defaultValidate = v10.New()

// fieldErrorToMessage returns a user-facing message for a validation field error.
func fieldErrorToMessage(e v10.FieldError) string {
	switch e.Tag() {
	case "required":
		return e.Field() + " is required"
	case "oneof":
		return e.Field() + " must be one of: " + e.Param()
	case "min":
		return e.Field() + " must be at least " + e.Param()
	case "number":
		return e.Field() + " must be a valid number"
	default:
		return e.Field() + " failed validation: " + e.Tag()
	}
}

// validateStruct runs go-validator on req and returns (status, message). (0, "") means valid.
// Shared by endpoints that only need struct-tag validation.
func validateStruct(req interface{}) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(v10.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}
