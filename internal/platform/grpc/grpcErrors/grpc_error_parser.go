package grpcerrors

import (
	"context"
	"database/sql"
	"math"

	"emperror.dev/errors"
	"github.com/go-playground/validator"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/constants"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	errorUtils "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils/errorutils"
	"google.golang.org/grpc/codes"
)

// https://github.com/grpc/grpc/blob/master/doc/http-grpc-status-mapping.md
// https://github.com/grpc/grpc/blob/master/doc/statuscodes.md

func ParseError(err error) GrpcErr {
	if err == nil {
		return nil
	}

	stackTrace := errorUtils.ErrorsWithStack(err)

	if customErr := customErrors.GetCustomError(err); customErr != nil {
		return parseCustomError(err, customErr, stackTrace)
	}

	return parseNonCustomError(err, stackTrace)
}

func parseCustomError(err error, customErr customErrors.CustomError, stackTrace string) GrpcErr {
	status := toGrpcCode(customErr.Status())

	switch {
	case customErrors.IsDomainError(err, customErr.Status()):
		return NewDomainGrpcError(status, customErr.Error(), stackTrace)
	case customErrors.IsApplicationError(err, customErr.Status()):
		return NewApplicationGrpcError(status, customErr.Error(), stackTrace)
	case customErrors.IsAPIError(err, customErr.Status()):
		return NewAPIGrpcError(status, customErr.Error(), stackTrace)
	case customErrors.IsBadRequestError(err):
		return NewBadRequestGrpcError(customErr.Error(), stackTrace)
	case customErrors.IsNotFoundError(err):
		return NewNotFoundErrorGrpcError(customErr.Error(), stackTrace)
	case customErrors.IsValidationError(err):
		return NewValidationGrpcError(customErr.Error(), stackTrace)
	case customErrors.IsUnAuthorizedError(err):
		return NewUnAuthorizedErrorGrpcError(customErr.Error(), stackTrace)
	case customErrors.IsForbiddenError(err):
		return NewForbiddenGrpcError(customErr.Error(), stackTrace)
	default:
		return parseRemainingCustomError(err, customErr, stackTrace, status)
	}
}

func parseRemainingCustomError(
	err error,
	customErr customErrors.CustomError,
	stackTrace string,
	status codes.Code,
) GrpcErr {
	switch {
	case customErrors.IsConflictError(err):
		return NewConflictGrpcError(customErr.Error(), stackTrace)
	case customErrors.IsInternalServerError(err):
		return NewInternalServerGrpcError(customErr.Error(), stackTrace)
	case customErrors.IsCustomError(err):
		return NewGrpcError(status, status.String(), customErr.Error(), stackTrace)
	case customErrors.IsUnMarshalingError(err):
		return NewInternalServerGrpcError(customErr.Error(), stackTrace)
	case customErrors.IsMarshalingError(err):
		return NewInternalServerGrpcError(customErr.Error(), stackTrace)
	default:
		return NewInternalServerGrpcError(err.Error(), stackTrace)
	}
}

func parseNonCustomError(err error, stackTrace string) GrpcErr {
	var validatorErr validator.ValidationErrors

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return NewNotFoundErrorGrpcError(err.Error(), stackTrace)
	case errors.Is(err, context.DeadlineExceeded):
		return NewGrpcError(
			codes.DeadlineExceeded,
			constants.ErrRequestTimeoutTitle,
			err.Error(),
			stackTrace,
		)
	case errors.As(err, &validatorErr):
		return NewValidationGrpcError(validatorErr.Error(), stackTrace)
	}

	return nil
}

// toGrpcCode maps a custom error status to a gRPC code, falling back to codes.Unknown for values outside the uint32 range.
func toGrpcCode(status int) codes.Code {
	if status < 0 || status > math.MaxUint32 {
		return codes.Unknown
	}

	return codes.Code(status)
}
