package customErrors

import (
	"net/http"
)

func NewNotFoundError(message string) NotFoundError {
	return &notFoundError{
		CustomError: newWrappedCustomError(nil, "not found error", http.StatusBadRequest, message),
	}
}

func NewNotFoundErrorWrap(err error, message string) NotFoundError {
	if err == nil {
		return NewNotFoundError(message)
	}

	return &notFoundError{
		CustomError: newWrappedCustomError(err, "not found error", http.StatusNotFound, message),
	}
}

type notFoundError struct {
	CustomError
}

type NotFoundError interface {
	CustomError
	isNotFoundError()
}

func (n *notFoundError) isNotFoundError() {
}

func IsNotFoundError(err error) bool {
	return matchesErrorType[NotFoundError](err)
}
