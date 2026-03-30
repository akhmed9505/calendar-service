// Package validator provides tools for validating data structures using struct tags.
package validator

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
)

// Validator encapsulates the logic for performing structural data validation.
type Validator struct {
	validate *validator.Validate
}

// New initializes and returns a new Validator instance.
func New() *Validator {
	return &Validator{
		validate: validator.New(),
	}
}

// Validate checks the provided struct against its defined validation tags.
func (v *Validator) Validate(i interface{}) error {
	return v.validate.Struct(i)
}

// FormatValidationErrors maps raw validation errors into a user-friendly field-to-message map.
func (v *Validator) FormatValidationErrors(err error) map[string]string {
	errorsMap := make(map[string]string)
	if err == nil {
		return errorsMap
	}

	var ve validator.ValidationErrors
	// If the error is not a specific validation error, return it as a general error.
	if ok := errors.As(err, &ve); !ok {
		errorsMap["error"] = err.Error()
		return errorsMap
	}

	// Iterate through validation failures and generate descriptive messages.
	for _, fe := range ve {
		field := fe.Field()
		var msg string

		switch fe.Tag() {
		case "required":
			msg = fmt.Sprintf("%s is required", field)
		case "uuid":
			msg = fmt.Sprintf("%s must be a valid UUID", field)
		case "datetime":
			msg = fmt.Sprintf("%s must be a valid date-time", field)
		default:
			msg = fmt.Sprintf("%s is invalid (%s)", field, fe.Tag())
		}

		errorsMap[field] = msg
	}

	return errorsMap
}
