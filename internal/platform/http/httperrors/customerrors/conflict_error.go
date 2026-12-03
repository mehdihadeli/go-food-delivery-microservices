package customErrors

import (
	"net/http"
)

func NewConflictError(message string) ConflictError {
	return NewConflictErrorWrap(nil, message)
}

func NewConflictErrorWrap(err error, message string) ConflictError {
	return &conflictError{
		CustomError: newWrappedCustomError(err, "conflict error", http.StatusConflict, message),
	}
}

type conflictError struct {
	CustomError
}

type ConflictError interface {
	CustomError
	isConflictError()
}

func (c *conflictError) isConflictError() {
}

func IsConflictError(err error) bool {
	return matchesErrorType[ConflictError](err)
}
