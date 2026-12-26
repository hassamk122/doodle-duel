package validation

import "github.com/go-playground/validator/v10"

func FormatErrors(err error) map[string]string {
	result := make(map[string]string)

	if validationError, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationError {
			result[fieldErr.Field()] = fieldErr.Tag()
		}

	}

	return result
}
