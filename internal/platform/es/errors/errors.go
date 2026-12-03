package errors

import (
	"emperror.dev/errors"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
)

var ErrInvalidEventType = errors.New("invalid event type")

func EventAlreadyExistsError() error {
	return customErrors.NewConflictError("domain_events event already exists in event registry")
}
