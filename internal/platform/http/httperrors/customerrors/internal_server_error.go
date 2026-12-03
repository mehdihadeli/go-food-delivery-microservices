package customErrors

import (
	"net/http"
)

func NewInternalServerError(message string) InternalServerError {
	return NewInternalServerErrorWrap(nil, message)
}

func NewInternalServerErrorWrap(err error, message string) InternalServerError {
	return &internalServerError{
		CustomError: newWrappedCustomError(err, "internal server error", http.StatusInternalServerError, message),
	}
}

type internalServerError struct {
	CustomError
}

type InternalServerError interface {
	CustomError
	isInternalServerError()
}

func (i *internalServerError) isInternalServerError() {
}

func IsInternalServerError(err error) bool {
	return matchesErrorType[InternalServerError](err)
}
