package customErrors

import (
	"net/http"
)

func NewValidationError(message string) ValidationError {
	return NewValidationErrorWrap(nil, message)
}

func NewValidationErrorWrap(err error, message string) ValidationError {
	return &validationError{
		CustomError: newWrappedCustomError(err, "validation error", http.StatusBadRequest, message),
	}
}

type validationError struct {
	CustomError
}

type ValidationError interface {
	BadRequestError
	isValidationError()
}

func (v *validationError) isValidationError() {
}

func (v *validationError) isBadRequestError() {
}

func IsValidationError(err error) bool {
	return matchesErrorType[ValidationError](err)
}
