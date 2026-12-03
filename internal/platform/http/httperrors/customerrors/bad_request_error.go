package customErrors

import (
	"net/http"
)

func NewBadRequestError(message string) BadRequestError {
	return NewBadRequestErrorWrap(nil, message)
}

func NewBadRequestErrorWrap(err error, message string) BadRequestError {
	return &badRequestError{
		CustomError: newWrappedCustomError(err, "bad request error", http.StatusBadRequest, message),
	}
}

type badRequestError struct {
	CustomError
}

type BadRequestError interface {
	CustomError
	isBadRequestError()
}

func (b *badRequestError) isBadRequestError() {
}

func IsBadRequestError(err error) bool {
	return matchesErrorType[BadRequestError](err)
}
