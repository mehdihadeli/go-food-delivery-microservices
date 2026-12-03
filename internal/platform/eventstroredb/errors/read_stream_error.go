package errors

import (
	"emperror.dev/errors"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
)

type readStreamError struct {
	customErrors.InternalServerError
}
type ReadStreamError interface {
	customErrors.InternalServerError
	IsReadStreamError() bool
}

func NewReadStreamError(err error) error {
	internal := customErrors.NewInternalServerErrorWrap(err, "unable to read events from stream")

	br := &readStreamError{
		InternalServerError: internal,
	}

	return errors.WithStackIf(br)
}

func (err *readStreamError) IsReadStreamError() bool {
	return true
}

func IsReadStreamError(err error) bool {
	var rs ReadStreamError
	if errors.As(err, &rs) {
		return rs.IsReadStreamError()
	}

	return false
}
