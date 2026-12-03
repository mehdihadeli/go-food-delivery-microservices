package customErrors

import (
	"net/http"
)

func NewUnAuthorizedError(message string) UnauthorizedError {
	return NewUnAuthorizedErrorWrap(nil, message)
}

func NewUnAuthorizedErrorWrap(err error, message string) UnauthorizedError {
	return &unauthorizedError{
		CustomError: newWrappedCustomError(err, "unauthorized error", http.StatusUnauthorized, message),
	}
}

type unauthorizedError struct {
	CustomError
}

type UnauthorizedError interface {
	CustomError
	isUnAuthorizedError()
}

func (u *unauthorizedError) isUnAuthorizedError() {
}

func IsUnAuthorizedError(err error) bool {
	return matchesErrorType[UnauthorizedError](err)
}
