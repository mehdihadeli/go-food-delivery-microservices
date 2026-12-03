package customErrors

import (
	"net/http"
)

func NewForbiddenError(message string) ForbiddenError {
	return NewForbiddenErrorWrap(nil, message)
}

func NewForbiddenErrorWrap(err error, message string) ForbiddenError {
	return &forbiddenError{
		CustomError: newWrappedCustomError(err, "forbidden error", http.StatusForbidden, message),
	}
}

type forbiddenError struct {
	CustomError
}

type ForbiddenError interface {
	CustomError
	isForbiddenError()
}

func (f *forbiddenError) isForbiddenError() {
}

func IsForbiddenError(err error) bool {
	return matchesErrorType[ForbiddenError](err)
}
