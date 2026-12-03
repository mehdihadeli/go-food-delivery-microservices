package customErrors

func NewAPIError(message string, code int) APIError {
	return NewAPIErrorWrap(nil, code, message)
}

func NewAPIErrorWrap(err error, code int, message string) APIError {
	return &apiError{
		CustomError: newWrappedCustomError(err, "api error", code, message),
	}
}

type apiError struct {
	CustomError
}

type APIError interface {
	CustomError
	isAPIError()
}

func (a *apiError) isAPIError() {
}

func IsAPIError(err error, code int) bool {
	return matchesErrorTypeWithStatus[APIError](err, code)
}
