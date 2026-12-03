package validator

import (
	"github.com/go-playground/validator"
)

// Validate attempts to validate the lead's values.
func Validate(input interface{}) error {
	return validator.New().Struct(input)
}
