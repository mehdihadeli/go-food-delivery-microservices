package customErrors

import (
	"net/http"
)

func domainErrors() kindedErrors[DomainError] {
	return kindedErrors[DomainError]{
		wrap: func(c CustomError) DomainError {
			return &domainError{CustomError: c}
		},
		kind:        "domain error",
		defaultCode: http.StatusBadRequest,
	}
}

type domainError struct {
	CustomError
}

type DomainError interface {
	CustomError
	isDomainError()
}

func (d *domainError) isDomainError() {
}

func IsDomainError(err error, code int) bool {
	return matchesErrorTypeWithStatus[DomainError](err, code)
}
