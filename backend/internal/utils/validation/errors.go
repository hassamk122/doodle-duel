package validation

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
)

func FormatErrors(err error) map[string]string {
	result := make(map[string]string)

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return result
	}

	for _, fieldErr := range validationErrors {
		var message string

		switch fieldErr.Tag() {
		case "required":
			message = "This field is required"
		case "email":
			message = "Invalid email address"
		case "min":
			message = fmt.Sprintf(
				"Must be at least %s characters",
				fieldErr.Param(),
			)
		case "max":
			message = fmt.Sprintf(
				"Must not exceed %s characters",
				fieldErr.Param(),
			)
		default:
			message = "Invalid value"
		}

		result[fieldErr.Field()] = message
	}

	return result
}
