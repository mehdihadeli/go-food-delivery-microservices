package customErrors

import (
	"fmt"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/contracts"
)

// https://klotzandrew.com/blog/error-handling-in-golang
// https://banzaicloud.com/blog/error-handling-go/
// https://dave.cheney.net/2016/04/27/dont-just-check-errors-handle-them-gracefully
// https://dave.cheney.net/2016/06/12/stack-traces-and-the-errors-package
// https://github.com/go-stack/stack
// https://github.com/juju/errors
// https://github.com/emperror/errors
// https://github.com/pkg/errors/issues/75
type customError struct {
	statusCode int
	message    string
	error
}

type CustomError interface {
	error
	contracts.Wrapper
	contracts.Causer
	contracts.Formatter
	isCustomError()
	Status() int
	Message() string
}

func NewCustomError(err error, code int, message string) CustomError {
	m := &customError{
		statusCode: code,
		error:      err,
		message:    message,
	}

	return m
}

func (e *customError) isCustomError() {
}

func (e *customError) Error() string {
	if e.error != nil {
		return e.error.Error()
	}

	return e.message
}

func (e *customError) Message() string {
	return e.message
}

func (e *customError) Status() int {
	return e.statusCode
}

func (e *customError) Cause() error {
	return e.error
}

func (e *customError) Unwrap() error {
	return e.error
}

func (e *customError) Format(s fmt.State, verb rune) {
	// with the +v flag, the call-stack of the cause is printed
	if verb == 'v' && s.Flag('+') {
		fmt.Fprintf(s, "%+v", e.Cause())

		return
	}

	switch verb {
	case 'v', 's', 'q':
		fmt.Fprint(s, e.Error())
	}
}

func GetCustomError(err error) CustomError {
	if IsCustomError(err) {
		var internalErr CustomError
		errors.As(err, &internalErr)

		return internalErr
	}

	return nil
}

func IsCustomError(err error) bool {
	return matchesErrorType[CustomError](err)
}

// newWrappedCustomError wraps err under the category prefix. When err is nil, a plain error carrying the prefix is used.
func newWrappedCustomError(err error, prefix string, code int, message string) CustomError {
	var cause error
	if err == nil {
		// `NewPlain` doesn't add stack-trace at all
		cause = errors.NewPlain(prefix)
	} else {
		// `WithMessage` doesn't add stack-trace at all
		cause = errors.WithMessage(err, prefix)
	}

	// `WrapIf` add stack-trace if not added before
	return NewCustomError(errors.WrapIf(cause, message), code, message)
}

// newKindedCustomError wraps a newly created CustomError into the concrete kind wrap builds.
func newKindedCustomError[T any](wrap func(CustomError) T, err error, prefix string, code int, message string) T {
	return wrap(newWrappedCustomError(err, prefix, code, message))
}

// matchesErrorType reports whether err is a T or wraps one.
func matchesErrorType[T CustomError](err error) bool {
	var target T

	return errors.As(err, &target)
}

// matchesErrorTypeWithStatus reports whether err is directly a T, or wraps a T with the given status code.
func matchesErrorTypeWithStatus[T CustomError](err error, code int) bool {
	if _, ok := any(err).(T); ok {
		return true
	}

	var target T
	if errors.As(err, &target) {
		return target.Status() == code
	}

	return false
}
