package customErrors

// kindedErrors builds the constructor family shared by application and domain errors.
type kindedErrors[T CustomError] struct {
	wrap        func(CustomError) T
	kind        string
	defaultCode int
}

func (k kindedErrors[T]) newError(message string) T {
	return k.newErrorWrapWithCode(nil, k.defaultCode, message)
}

func (k kindedErrors[T]) newErrorWithCode(message string, code int) T {
	return k.newErrorWrapWithCode(nil, code, message)
}

func (k kindedErrors[T]) newErrorWrap(err error, message string) T {
	return k.newErrorWrapWithCode(err, k.defaultCode, message)
}

func (k kindedErrors[T]) newErrorWrapWithCode(err error, code int, message string) T {
	return newKindedCustomError(k.wrap, err, k.kind, code, message)
}

func NewApplicationError(message string) ApplicationError {
	return applicationErrors().newError(message)
}

func NewApplicationErrorWithCode(message string, code int) ApplicationError {
	return applicationErrors().newErrorWithCode(message, code)
}

func NewApplicationErrorWrap(err error, message string) ApplicationError {
	return applicationErrors().newErrorWrap(err, message)
}

func NewApplicationErrorWrapWithCode(err error, code int, message string) ApplicationError {
	return applicationErrors().newErrorWrapWithCode(err, code, message)
}

func NewDomainError(message string) DomainError {
	return domainErrors().newError(message)
}

func NewDomainErrorWithCode(message string, code int) DomainError {
	return domainErrors().newErrorWithCode(message, code)
}

func NewDomainErrorWrap(err error, message string) DomainError {
	return domainErrors().newErrorWrap(err, message)
}

func NewDomainErrorWithCodeWrap(err error, code int, message string) DomainError {
	return domainErrors().newErrorWrapWithCode(err, code, message)
}
