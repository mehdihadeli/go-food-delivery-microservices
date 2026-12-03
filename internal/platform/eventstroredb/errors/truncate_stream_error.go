package errors

import (
	"fmt"

	"emperror.dev/errors"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
)

type truncateStreamError struct {
	customErrors.InternalServerError
}

type TruncateStreamError interface {
	customErrors.InternalServerError
	IsTruncateStreamError() bool
}

func NewTruncateStreamError(err error, streamID string) error {
	internal := customErrors.NewInternalServerErrorWrap(err, fmt.Sprintf("unable to truncate stream %s", streamID))
	br := &truncateStreamError{
		InternalServerError: internal,
	}

	return errors.WithStackIf(br)
}

func (err *truncateStreamError) IsTruncateStreamError() bool {
	return true
}

func IsTruncateStreamError(err error) bool {
	var rs TruncateStreamError
	if errors.As(err, &rs) {
		return rs.IsTruncateStreamError()
	}

	return false
}
