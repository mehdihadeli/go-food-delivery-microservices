package errorUtils

import (
	"testing"

	"emperror.dev/errors"
	"github.com/stretchr/testify/assert"
)

func Test_StackTraceWithErrors(t *testing.T) {
	t.Parallel()

	err := errors.WithMessage(errors.New("handling bad request"), "this is a bad-request")
	err = errors.WrapIf(err, "outer error message")

	res := ErrorsWithStack(err)
	t.Log(res)
}

func Test_StackTrace(t *testing.T) {
	t.Parallel()

	err := errors.WithMessage(errors.New("handling bad request"), "this is a bad-request")
	err = errors.WrapIf(err, "outer error message")

	res := StackTrace(err)
	t.Log(res)
}

func Test_RootStackTrace(t *testing.T) {
	t.Parallel()

	err := errors.WithMessage(errors.New("handling bad request"), "this is a bad-request")
	err = errors.WrapIf(err, "outer error message")

	res := RootStackTrace(err)
	t.Log(res)
}

func Test_All_Level_Stack_Trace(t *testing.T) {
	t.Parallel()

	err := errors.WrapIf(errors.New("handling bad request"), "this is a bad-request")
	err = errors.WrapIf(err, "outer error message")

	res := ErrorsWithStack(err)
	t.Log(res)
}

func Test_Errors_Without_Stack_Trace(t *testing.T) {
	t.Parallel()

	err := errors.WrapIf(errors.New("handling bad request"), "this is a bad-request")
	err = errors.WrapIf(err, "outer error message")

	res := ErrorsWithoutStack(err, true)
	t.Log(res)
	assert.Contains(t, res, "outer error message\nthis is a bad-request\nhandling bad request")

	res = ErrorsWithoutStack(err, false)
	t.Log(res)
	assert.Contains(t, res, "outer error message: this is a bad-request: handling bad request")
}
