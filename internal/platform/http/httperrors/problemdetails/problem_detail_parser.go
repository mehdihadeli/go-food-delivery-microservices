package problemDetails

import (
	"context"
	"database/sql"
	"net/http"
	"reflect"

	"emperror.dev/errors"
	"github.com/go-playground/validator"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/constants"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	errorUtils "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils/errorutils"
)

type ProblemDetailParser struct {
	internalErrors map[reflect.Type]func(err error) ProblemDetailErr
}

type ErrorParserFunc func(err error) ProblemDetailErr

func NewProblemDetailParser(
	builder func(builder *OptionBuilder),
) *ProblemDetailParser {
	optionBuilder := NewOptionBuilder()
	builder(optionBuilder)
	items := optionBuilder.Build()

	return &ProblemDetailParser{internalErrors: items}
}

func (p *ProblemDetailParser) ResolveError(err error) ProblemDetailErr {
	errType := typeMapper.GetReflectType(err)
	problem := p.internalErrors[errType]

	if problem != nil {
		return problem(err)
	}

	return nil
}

func ParseError(err error) ProblemDetailErr {
	if err == nil {
		return nil
	}

	stackTrace := errorUtils.ErrorsWithStack(err)

	if customErr := customErrors.GetCustomError(err); customErr != nil {
		return parseCustomError(err, customErr, stackTrace)
	}

	return parseNonCustomError(err, stackTrace)
}

func parseCustomError(
	err error,
	customErr customErrors.CustomError,
	stackTrace string,
) ProblemDetailErr {
	if problem := parseTypedCustomError(err, customErr, stackTrace); problem != nil {
		return problem
	}

	if problem := parseSimpleCustomError(err, customErr, stackTrace); problem != nil {
		return problem
	}

	return NewInternalServerProblemDetail(err.Error(), stackTrace)
}

func parseTypedCustomError(
	err error,
	customErr customErrors.CustomError,
	stackTrace string,
) ProblemDetailErr {
	switch {
	case customErrors.IsDomainError(err, customErr.Status()):
		return NewDomainProblemDetail(
			customErr.Status(),
			customErr.Error(),
			stackTrace,
		)
	case customErrors.IsApplicationError(err, customErr.Status()):
		return NewApplicationProblemDetail(
			customErr.Status(),
			customErr.Error(),
			stackTrace,
		)
	case customErrors.IsAPIError(err, customErr.Status()):
		return NewAPIProblemDetail(
			customErr.Status(),
			customErr.Error(),
			stackTrace,
		)
	case customErrors.IsBadRequestError(err):
		return NewBadRequestProblemDetail(customErr.Error(), stackTrace)
	case customErrors.IsNotFoundError(err):
		return NewNotFoundErrorProblemDetail(customErr.Error(), stackTrace)
	case customErrors.IsValidationError(err):
		return NewValidationProblemDetail(customErr.Error(), stackTrace)
	default:
		return nil
	}
}

func parseSimpleCustomError(
	err error,
	customErr customErrors.CustomError,
	stackTrace string,
) ProblemDetailErr {
	switch {
	case customErrors.IsUnAuthorizedError(err):
		return NewUnAuthorizedErrorProblemDetail(
			customErr.Error(),
			stackTrace,
		)
	case customErrors.IsForbiddenError(err):
		return NewForbiddenProblemDetail(customErr.Error(), stackTrace)
	case customErrors.IsConflictError(err):
		return NewConflictProblemDetail(customErr.Error(), stackTrace)
	case customErrors.IsInternalServerError(err):
		return NewInternalServerProblemDetail(customErr.Error(), stackTrace)
	case customErrors.IsCustomError(err):
		return NewProblemDetailFromCodeAndDetail(
			customErr.Status(),
			customErr.Error(),
			stackTrace,
		)
	default:
		return nil
	}
}

func parseNonCustomError(err error, stackTrace string) ProblemDetailErr {
	var validatorErr validator.ValidationErrors

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return NewNotFoundErrorProblemDetail(err.Error(), stackTrace)
	case errors.Is(err, context.DeadlineExceeded):
		return NewProblemDetail(
			http.StatusRequestTimeout,
			constants.ErrRequestTimeoutTitle,
			err.Error(),
			stackTrace,
		)
	case errors.As(err, &validatorErr):
		return NewValidationProblemDetail(validatorErr.Error(), stackTrace)
	default:
		return NewInternalServerProblemDetail(err.Error(), stackTrace)
	}
}
