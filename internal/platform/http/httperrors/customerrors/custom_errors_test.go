package customErrors

import (
	"net/http"
	"testing"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/contracts"
	errorUtils "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils/errorutils"
	"github.com/stretchr/testify/assert"
)

// assertCodedErrorBehavior checks the behavior shared by the domain and application error kinds.
func assertCodedErrorBehavior[T CustomError](
	t *testing.T,
	newErr func(err error, code int, message string) T,
	isErr func(err error, code int) bool,
	label string,
	kind string,
	rootErr2Code int,
) {
	t.Helper()

	rootErr2 := newErr(nil, rootErr2Code, "domain_events event already exists in event registry")

	// `NewPlain` doesn't add stack-trace but `New` will add stack-trace
	rootErr := errors.NewPlain("handling " + label + " errorUtils")
	typedErr := newErr(rootErr, 400, "this is a "+label+" errorUtils")
	err := errors.WithMessage(typedErr, "outer errorUtils wrapper")

	assert.True(t, isErr(err, 400))
	assert.True(t, isErr(rootErr2, rootErr2Code))
	assert.True(t, IsCustomError(err))
	assert.True(t, IsCustomError(rootErr2))

	var target T
	errors.As(err, &target)

	_, isConflict := any(typedErr).(ConflictError)
	assert.False(t, isConflict)

	_, isConflict2 := any(target).(ConflictError)
	assert.False(t, isConflict2)

	assert.True(t, isErr(typedErr, 400))
	assert.True(t, isErr(target, 400))
	assert.False(t, isErr(NewConflictError("conflict error"), 400))

	assert.Equal(t, 400, target.Status())
	assert.Equal(t, "this is a "+label+" errorUtils", target.Message())
	assert.Equal(
		t,
		"this is a "+label+" errorUtils: "+kind+": handling "+label+" errorUtils",
		target.Error(),
	)
	assert.NotNil(t, target.Unwrap())
	assert.NotNil(t, target.Cause())

	logErrorStack(t, err)
}

func Test_Domain_Err(t *testing.T) {
	t.Parallel()

	assertCodedErrorBehavior(
		t,
		NewDomainErrorWithCodeWrap,
		IsDomainError,
		"domain_events",
		"domain error",
		http.StatusBadRequest,
	)
}

func Test_Application_Err(t *testing.T) {
	t.Parallel()

	assertCodedErrorBehavior(
		t,
		NewApplicationErrorWrapWithCode,
		IsApplicationError,
		"application_exceptions",
		"application error",
		http.StatusInternalServerError,
	)
}

func Test_Api_Err(t *testing.T) {
	t.Parallel()

	rootErr2 := NewAPIErrorWrap(
		nil,
		http.StatusBadRequest,
		"domain_events event already exists in event registry",
	)

	// `NewPlain` doesn't add stack-trace but `New` will add stack-trace
	rootErr := errors.NewPlain("handling api_exceptions errorUtils")
	appErr := NewAPIErrorWrap(
		rootErr,
		400,
		"this is a api_exceptions errorUtils",
	)
	err := errors.WithMessage(appErr, "outer errorUtils wrapper")

	assert.True(t, IsAPIError(err, 400))
	assert.True(t, IsAPIError(rootErr2, 500))
	assert.True(t, IsCustomError(err))
	assert.True(t, IsCustomError(rootErr2))

	var apiError APIError

	errors.As(err, &apiError)

	_, isConflict := appErr.(ConflictError)
	assert.False(t, isConflict)

	_, isConflict2 := apiError.(ConflictError)
	assert.False(t, isConflict2)

	assert.True(t, IsAPIError(appErr, 400))
	assert.True(t, IsAPIError(apiError, 400))
	assert.False(t, IsAPIError(NewConflictError("conflict error"), 400))

	assert.Equal(t, 400, apiError.Status())
	assert.Equal(t, "this is a api_exceptions errorUtils", apiError.Message())
	assert.Equal(
		t,
		"this is a api_exceptions errorUtils: api error: handling api_exceptions errorUtils",
		apiError.Error(),
	)
	assert.NotNil(t, apiError.Unwrap())
	assert.NotNil(t, apiError.Cause())

	logErrorStack(t, err)
}

func Test_BadRequest_Err(t *testing.T) {
	t.Parallel()

	rootErr2 := NewBadRequestErrorWrap(nil, "domain_events event already exists in event registry")

	// `NewPlain` doesn't add stack-trace but `New` will add stack-trace
	rootErr := errors.NewPlain("handling bad request errorUtils")
	badErr := NewBadRequestErrorWrap(rootErr, "this is a bad request errorUtils")
	err := errors.WithMessage(badErr, "outer errorUtils wrapper")

	assert.True(t, IsBadRequestError(err))
	assert.True(t, IsCustomError(err))
	assert.True(t, IsCustomError(rootErr2))

	var customError CustomError

	errors.As(err, &customError)

	var customError2 CustomError

	errors.As(err, &customError2)

	assert.NotNil(t, customError2)

	var badRequestError BadRequestError

	errors.As(err, &badRequestError)

	_, isConflict := badErr.(ConflictError)
	assert.False(t, isConflict)

	_, isConflict2 := badRequestError.(ConflictError)
	assert.False(t, isConflict2)

	assert.True(t, IsBadRequestError(badErr))
	assert.True(t, IsBadRequestError(badRequestError))
	assert.False(t, IsBadRequestError(NewConflictError("conflict error")))

	assert.Equal(t, 400, badRequestError.Status())
	assert.Equal(t, "this is a bad request errorUtils", badRequestError.Message())
	assert.Equal(
		t,
		"this is a bad request errorUtils: bad request error: handling bad request errorUtils",
		badRequestError.Error(),
	)
	assert.NotNil(t, badRequestError.Unwrap())
	assert.NotNil(t, badRequestError.Cause())

	logErrorStack(t, err)
}

func Test_NotFound_Err(t *testing.T) {
	t.Parallel()

	// `NewPlain` doesn't add stack-trace but `New` will add stack-trace
	rootErr := errors.NewPlain("handling not found errorUtils")
	notFoundErr := NewNotFoundErrorWrap(rootErr, "this is a not found errorUtils")
	err := errors.WithMessage(notFoundErr, "outer errorUtils wrapper")

	assert.True(t, IsNotFoundError(err))
	assert.True(t, IsCustomError(err))

	var notFound NotFoundError
	errors.As(err, &notFound)

	_, isConflict := notFoundErr.(ConflictError)
	assert.False(t, isConflict)

	_, isConflict2 := notFound.(ConflictError)
	assert.False(t, isConflict2)

	assert.True(t, IsNotFoundError(notFoundErr))
	assert.True(t, IsNotFoundError(notFound))
	assert.False(t, IsNotFoundError(NewConflictError("conflict error")))

	assert.Equal(t, http.StatusNotFound, notFound.Status())
	assert.Equal(t, "this is a not found errorUtils", notFound.Message())
	assert.Equal(
		t,
		"this is a not found errorUtils: not found error: handling not found errorUtils",
		notFound.Error(),
	)
	assert.NotNil(t, notFound.Unwrap())
	assert.NotNil(t, notFound.Cause())

	logErrorStack(t, err)
}

// assertStatusErrorBehavior checks the behavior shared by the fixed-status error kinds.
func assertStatusErrorBehavior[T CustomError](
	t *testing.T,
	newErr func(err error, message string) T,
	isErr func(err error) bool,
	kind string,
	status int,
) {
	t.Helper()

	// `NewPlain` doesn't add stack-trace but `New` will add stack-trace
	rootErr := errors.NewPlain("handling " + kind + " errorUtils")
	typedErr := newErr(rootErr, "this is a "+kind+" errorUtils")
	err := errors.WithMessage(typedErr, "outer errorUtils wrapper")

	assert.True(t, isErr(err))
	assert.True(t, IsCustomError(err))

	var target T
	errors.As(err, &target)

	assert.True(t, isErr(target))
	assert.False(t, isErr(NewConflictError("conflict error")))

	assert.Equal(t, status, target.Status())
	assert.Equal(t, "this is a "+kind+" errorUtils", target.Message())
	assert.Equal(
		t,
		"this is a "+kind+" errorUtils: "+kind+" error: handling "+kind+" errorUtils",
		target.Error(),
	)
	assert.NotNil(t, target.Unwrap())
	assert.NotNil(t, target.Cause())

	logErrorStack(t, err)
}

func Test_Internal_Server_Error(t *testing.T) {
	t.Parallel()

	assertStatusErrorBehavior(
		t,
		NewInternalServerErrorWrap,
		IsInternalServerError,
		"internal server",
		http.StatusInternalServerError,
	)
}

func Test_Forbidden_Error(t *testing.T) {
	t.Parallel()

	assertStatusErrorBehavior(
		t,
		NewForbiddenErrorWrap,
		IsForbiddenError,
		"forbidden",
		http.StatusForbidden,
	)
}

func Test_Marshaling_Error(t *testing.T) {
	t.Parallel()

	rootErr2 := NewMarshalingErrorWrap(nil, "domain_events event already exists in event registry")

	rootErr := errors.NewPlain("handling marshaling errorUtils")
	marshalErr := NewMarshalingErrorWrap(rootErr, "this is a marshaling errorUtils")
	err := errors.WithMessage(marshalErr, "outer errorUtils wrapper")

	assert.True(t, IsInternalServerError(err))
	assert.True(t, IsInternalServerError(rootErr2))
	assert.True(t, IsCustomError(err))
	assert.True(t, IsCustomError(rootErr2))

	assert.True(t, IsMarshalingError(err))
	assert.True(t, IsMarshalingError(rootErr2))

	var marshallingErr MarshalingError
	errors.As(err, &marshallingErr)

	assert.True(t, IsMarshalingError(marshallingErr))
	assert.False(t, IsMarshalingError(NewConflictError("conflict error")))

	assert.Equal(t, 500, marshallingErr.Status())
	assert.Equal(t, "this is a marshaling errorUtils", marshallingErr.Message())
	assert.Equal(
		t,
		"this is a marshaling errorUtils: marshaling error: handling marshaling errorUtils",
		marshallingErr.Error(),
	)
	assert.NotNil(t, marshallingErr.Unwrap())
	assert.NotNil(t, marshallingErr.Cause())

	logErrorStack(t, err)
}

func Test_Validation_Error(t *testing.T) {
	t.Parallel()

	rootErr2 := NewValidationErrorWrap(nil, "domain_events event already exists in event registry")

	rootErr := errors.New("handling validation errorUtils")
	validationErr := NewValidationErrorWrap(rootErr, "this is a validation errorUtils")
	err := errors.WithMessage(validationErr, "this is a top error message")

	assert.True(t, IsBadRequestError(err))
	assert.True(t, IsBadRequestError(rootErr2))
	assert.True(t, IsCustomError(err))
	assert.True(t, IsCustomError(rootErr2))

	assert.True(t, IsValidationError(err))
	assert.True(t, IsValidationError(rootErr2))

	var customErr CustomError

	errors.As(err, &customErr)

	var customErr2 CustomError

	errors.As(rootErr2, &customErr2)

	assert.NotNil(t, customErr)
	assert.NotNil(t, customErr2)

	assert.Equal(t, http.StatusBadRequest, customErr.Status())
	assert.Equal(t, "this is a validation errorUtils", customErr.Message())
	assert.Equal(
		t,
		"this is a validation errorUtils: validation error: handling validation errorUtils",
		customErr.Error(),
	)
	assert.NotNil(t, customErr.Unwrap())
	assert.NotNil(t, customErr.Cause())

	logErrorStack(t, err)
}

func Test_Conflict_Error(t *testing.T) {
	t.Parallel()

	rootErr2 := NewConflictErrorWrap(nil, "domain_events event already exists in event registry")

	// `NewPlain` doesn't add stack-trace but `New` will add stack-trace
	rootErr := errors.NewPlain("handling conflict errorUtils")
	conflictErr := NewConflictErrorWrap(rootErr, "this is a conflict errorUtils")
	err := errors.WithMessage(conflictErr, "this is a top error message")

	assert.True(t, IsCustomError(err))
	assert.True(t, IsConflictError(err))
	assert.True(t, IsCustomError(rootErr2))
	assert.True(t, IsConflictError(rootErr2))

	var conflictError ConflictError
	errors.As(err, &conflictError)

	assert.Equal(t, 409, conflictError.Status())
	assert.Equal(t, "this is a conflict errorUtils", conflictError.Message())
	assert.Equal(
		t,
		"this is a conflict errorUtils: conflict error: handling conflict errorUtils",
		conflictError.Error(),
	)
	assert.NotNil(t, conflictError.Unwrap())
	assert.NotNil(t, conflictError.Cause())

	logErrorStack(t, err)
}

func logErrorStack(t *testing.T, err error) {
	t.Helper()

	t.Log(errorUtils.ErrorsWithoutStack(err, false))

	var stackErr contracts.StackTracer
	// https://dave.cheney.net/2016/06/12/stack-traces-and-the-errors-package
	if ok := errors.As(err, &stackErr); ok {
		t.Log(errorUtils.ErrorsWithStack(err))
	}
}
