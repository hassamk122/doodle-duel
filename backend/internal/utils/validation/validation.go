package validation

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate := validator.New()

	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]

		if name == "_" {
			return ""
		}

		if name == "" {
			return field.Name
		}

		return name
	})

}

func Validate(dto any) error {
	return validate.Struct(dto)
}
