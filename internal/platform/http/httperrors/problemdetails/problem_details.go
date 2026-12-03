package problemDetails

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"time"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/contracts"
	defaultLogger "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/defaultlogger"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

const (
	ContentTypeJSON = "application_exceptions/problem+json"
)

type ProblemDetailFunc[E error] func(err E) ProblemDetailErr

// ProblemDetailRegistry maps error types to the functions that build their problem details.
type ProblemDetailRegistry struct {
	typeRegistry      *typeMapper.TypeMapper
	internalErrorMaps map[reflect.Type]func(err error) ProblemDetailErr
}

func NewProblemDetailRegistry(typeRegistry *typeMapper.TypeMapper) *ProblemDetailRegistry {
	return &ProblemDetailRegistry{
		typeRegistry:      typeRegistry,
		internalErrorMaps: map[reflect.Type]func(err error) ProblemDetailErr{},
	}
}

// ProblemDetailErr ProblemDetail error interface.
type ProblemDetailErr interface {
	GetStatus() int
	SetStatus(status int) ProblemDetailErr
	GetTitle() string
	SetTitle(title string) ProblemDetailErr
	GetStackTrace() string
	SetStackTrace(stackTrace string) ProblemDetailErr
	GetDetail() string
	SetDetail(detail string) ProblemDetailErr
	GetType() string
	SetType(typ string) ProblemDetailErr
	Error() string
	ErrBody() error
}

// ProblemDetail error struct.
type problemDetail struct {
	Status     int       `json:"status,omitempty"`
	Title      string    `json:"title,omitempty"`
	Detail     string    `json:"detail,omitempty"`
	Type       string    `json:"type,omitempty"`
	Timestamp  time.Time `json:"timestamp,omitempty"`
	StackTrace string    `json:"stackTrace,omitempty"`
}

// ErrBody Error body.
func (p *problemDetail) ErrBody() error {
	return p
}

// Error  Error() interface method.
func (p *problemDetail) Error() string {
	return fmt.Sprintf(
		"Error Title: %s - Error Status: %d - Error Detail: %s",
		p.Title,
		p.Status,
		p.Detail,
	)
}

func (p *problemDetail) GetStatus() int {
	return p.Status
}

func (p *problemDetail) SetStatus(status int) ProblemDetailErr {
	p.Status = status

	return p
}

func (p *problemDetail) GetTitle() string {
	return p.Title
}

func (p *problemDetail) SetTitle(title string) ProblemDetailErr {
	p.Title = title

	return p
}

func (p *problemDetail) GetType() string {
	return p.Type
}

func (p *problemDetail) SetType(typ string) ProblemDetailErr {
	p.Type = typ

	return p
}

func (p *problemDetail) GetDetail() string {
	return p.Detail
}

func (p *problemDetail) SetDetail(detail string) ProblemDetailErr {
	p.Detail = detail

	return p
}

func (p *problemDetail) GetStackTrace() string {
	return p.StackTrace
}

func (p *problemDetail) SetStackTrace(stackTrace string) ProblemDetailErr {
	p.StackTrace = stackTrace

	return p
}

// NewProblemDetail New ProblemDetail Error.
func NewProblemDetail(
	status int,
	title string,
	detail string,
	stackTrace string,
) ProblemDetailErr {
	problemDetail := &problemDetail{
		Status:     status,
		Title:      title,
		Timestamp:  time.Now(),
		Detail:     detail,
		Type:       getDefaultType(status),
		StackTrace: stackTrace,
	}

	return problemDetail
}

// NewProblemDetailFromCode New ProblemDetail Error With Message.
func NewProblemDetailFromCode(status int, stackTrace string) ProblemDetailErr {
	return &problemDetail{
		Status:     status,
		Title:      http.StatusText(status),
		Timestamp:  time.Now(),
		Type:       getDefaultType(status),
		StackTrace: stackTrace,
	}
}

// NewProblemDetailFromCodeAndDetail New ProblemDetail Error With Message.
func NewProblemDetailFromCodeAndDetail(
	status int,
	detail string,
	stackTrace string,
) ProblemDetailErr {
	return &problemDetail{
		Status:     status,
		Title:      http.StatusText(status),
		Detail:     detail,
		Timestamp:  time.Now(),
		Type:       getDefaultType(status),
		StackTrace: stackTrace,
	}
}

func Map[E error](registry *ProblemDetailRegistry, problem ProblemDetailFunc[E]) {
	errorType := typeMapper.GetGenericTypeByT[E]()
	if errorType.Kind() == reflect.Interface {
		types := typeMapper.TypesImplementedInterface[E](registry.typeRegistry)
		for _, t := range types {
			registry.internalErrorMaps[t] = func(err error) ProblemDetailErr {
				return problem(assertErrorType[E](err))
			}
		}
	} else {
		registry.internalErrorMaps[errorType] = func(err error) ProblemDetailErr {
			return problem(assertErrorType[E](err))
		}
	}
}

func assertErrorType[E error](err error) E {
	typed, ok := any(err).(E)
	if !ok {
		panic(fmt.Sprintf("problem detail: unexpected error type %T", err))
	}

	return typed
}

func (r *ProblemDetailRegistry) ResolveProblemDetail(err error) ProblemDetailErr {
	resolvedErr := err
	for {
		_, ok := resolvedErr.(contracts.StackTracer)
		if ok {
			resolvedErr = errors.Unwrap(err)
		} else {
			break
		}
	}

	errorType := typeMapper.GetReflectType(resolvedErr)
	problem := r.internalErrorMaps[errorType]

	if problem != nil {
		return problem(resolvedErr)
	}

	return nil
}

// WriteTo writes the JSON Problem to an HTTP Response Writer.
func WriteTo(p ProblemDetailErr, w http.ResponseWriter) (int, error) {
	defaultLogger.GetLogger().Error(p.Error())
	stackTrace := p.GetStackTrace()
	fmt.Fprintln(os.Stdout, stackTrace)

	writeHeaderTo(p, w)

	marshal, err := json.Marshal(&p)
	if err != nil {
		return 0, err
	}

	return w.Write(marshal)
}

func writeHeaderTo(p ProblemDetailErr, w http.ResponseWriter) {
	w.Header().Set("Content-Type", ContentTypeJSON)

	status := p.GetStatus()
	if status == 0 {
		status = http.StatusInternalServerError
	}

	w.WriteHeader(status)
}

func getDefaultType(statusCode int) string {
	return fmt.Sprintf("https://httpstatuses.io/%d", statusCode)
}
