package errors

import (
	"fmt"

	"emperror.dev/errors"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
)

type deleteStreamError struct {
	customErrors.InternalServerError
}

type DeleteStreamError interface {
	customErrors.InternalServerError
	IsDeleteStreamError() bool
}

func NewDeleteStreamError(err error, streamID string) error {
	internal := customErrors.NewInternalServerErrorWrap(err, fmt.Sprintf("unable to delete stream %s", streamID))

	br := &deleteStreamError{
		InternalServerError: internal,
	}

	return errors.WithStackIf(br)
}

func (err *deleteStreamError) IsDeleteStreamError() bool {
	return true
}

func IsDeleteStreamError(err error) bool {
	var ds DeleteStreamError
	if errors.As(err, &ds) {
		return ds.IsDeleteStreamError()
	}

	return false
}
