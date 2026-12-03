package errors

import (
	"fmt"

	"emperror.dev/errors"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
)

type appendToStreamError struct {
	customErrors.BadRequestError
}

type AppendToStreamError interface {
	customErrors.BadRequestError
	IsAppendToStreamError() bool
}

func NewAppendToStreamError(err error, streamID string) error {
	bad := customErrors.NewBadRequestErrorWrap(err, fmt.Sprintf("unable to append events to stream %s", streamID))
	br := &appendToStreamError{
		BadRequestError: bad,
	}

	return errors.WithStackIf(br)
}

func (err *appendToStreamError) IsAppendToStreamError() bool {
	return true
}

func IsAppendToStreamError(err error) bool {
	var an AppendToStreamError
	if errors.As(err, &an) {
		return an.IsAppendToStreamError()
	}

	return false
}
