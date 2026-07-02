package validator

import (
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func Validate[T any](input T) error {
	return validate.Struct(input)
}
