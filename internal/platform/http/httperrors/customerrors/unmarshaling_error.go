package customErrors

import (
	"net/http"
)

func NewUnMarshalingError(message string) UnMarshalingError {
	return NewUnMarshalingErrorWrap(nil, message)
}

func NewUnMarshalingErrorWrap(err error, message string) UnMarshalingError {
	return &unMarshalingError{
		CustomError: newWrappedCustomError(err, "unMarshaling error", http.StatusInternalServerError, message),
	}
}

type unMarshalingError struct {
	CustomError
}

type UnMarshalingError interface {
	InternalServerError
	isUnMarshalingError()
}

func (u *unMarshalingError) isUnMarshalingError() {
}

func (u *unMarshalingError) isInternalServerError() {
}

func IsUnMarshalingError(err error) bool {
	return matchesErrorType[UnMarshalingError](err)
}
