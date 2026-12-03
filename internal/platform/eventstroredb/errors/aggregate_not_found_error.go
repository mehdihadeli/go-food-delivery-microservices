package errors

import (
	"fmt"

	"emperror.dev/errors"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	uuid "github.com/satori/go.uuid"
)

// https://klotzandrew.com/blog/error-handling-in-golang/
// https://banzaicloud.com/blog/error-handling-go/

type aggregateNotFoundError struct {
	customErrors.NotFoundError
}

type AggregateNotFoundError interface {
	customErrors.NotFoundError
	IsAggregateNotFoundError() bool
}

func NewAggregateNotFoundError(err error, id uuid.UUID) error {
	notFound := customErrors.NewNotFoundErrorWrap(err, fmt.Sprintf("aggregtae with id %s not found", id.String()))
	br := &aggregateNotFoundError{
		NotFoundError: notFound,
	}

	return errors.WithStackIf(br)
}

func (err *aggregateNotFoundError) IsAggregateNotFoundError() bool {
	return true
}

func IsAggregateNotFoundError(err error) bool {
	var an AggregateNotFoundError
	if errors.As(err, &an) {
		return an.IsAggregateNotFoundError()
	}

	return false
}
