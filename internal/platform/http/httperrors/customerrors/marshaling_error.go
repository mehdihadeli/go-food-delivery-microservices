package customErrors

import (
	"net/http"
)

func NewMarshalingError(message string) MarshalingError {
	return NewMarshalingErrorWrap(nil, message)
}

func NewMarshalingErrorWrap(err error, message string) MarshalingError {
	return &marshalingError{
		CustomError: newWrappedCustomError(err, "marshaling error", http.StatusInternalServerError, message),
	}
}

type marshalingError struct {
	CustomError
}

type MarshalingError interface {
	InternalServerError
	isMarshalingError()
}

func (m *marshalingError) isMarshalingError() {
}

func (m *marshalingError) isInternalServerError() {
}

func IsMarshalingError(err error) bool {
	return matchesErrorType[MarshalingError](err)
}
