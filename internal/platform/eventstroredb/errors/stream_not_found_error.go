package errors

import (
	"fmt"

	"emperror.dev/errors"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
)

type streamNotFoundError struct {
	customErrors.NotFoundError
}

type StreamNotFoundError interface {
	customErrors.NotFoundError
	IsStreamNotFoundError() bool
}

func NewStreamNotFoundError(err error, streamID string) error {
	notFound := customErrors.NewNotFoundErrorWrap(err, fmt.Sprintf("stream with streamId %s not found", streamID))
	br := &streamNotFoundError{
		NotFoundError: notFound,
	}

	return errors.WithStackIf(br)
}

func (err *streamNotFoundError) IsStreamNotFoundError() bool {
	return true
}

func IsStreamNotFoundError(err error) bool {
	var rs StreamNotFoundError
	if errors.As(err, &rs) {
		return rs.IsStreamNotFoundError()
	}

	return false
}
