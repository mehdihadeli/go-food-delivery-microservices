package customErrors

import (
	"net/http"
)

func applicationErrors() kindedErrors[ApplicationError] {
	return kindedErrors[ApplicationError]{
		wrap: func(c CustomError) ApplicationError {
			return &applicationError{CustomError: c}
		},
		kind:        "application error",
		defaultCode: http.StatusInternalServerError,
	}
}

type applicationError struct {
	CustomError
}

type ApplicationError interface {
	CustomError
	isApplicationError()
}

func (a *applicationError) isApplicationError() {
}

func IsApplicationError(err error, code int) bool {
	return matchesErrorTypeWithStatus[ApplicationError](err, code)
}
