package grpcerrors

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	defaultLogger "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/defaultlogger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type grpcErr struct {
	Status     codes.Code `json:"status,omitempty"`
	Title      string     `json:"title,omitempty"`
	Detail     string     `json:"detail,omitempty"`
	Timestamp  time.Time  `json:"timestamp,omitempty"`
	StackTrace string     `json:"stackTrace,omitempty"`
}

type GrpcErr interface {
	GetStatus() codes.Code
	SetStatus(status codes.Code) GrpcErr
	GetTitle() string
	SetTitle(title string) GrpcErr
	GetStackTrace() string
	SetStackTrace(stackTrace string) GrpcErr
	GetDetail() string
	SetDetail(detail string) GrpcErr
	Error() string
	ErrBody() error
	ToJSON() string
	ToGrpcResponseErr() error
}

func NewGrpcError(
	statusCode codes.Code,
	title string,
	detail string,
	stackTrace string,
) GrpcErr {
	grpcErr := &grpcErr{
		Status:     statusCode,
		Title:      title,
		Timestamp:  time.Now(),
		Detail:     detail,
		StackTrace: stackTrace,
	}

	return grpcErr
}

// ErrBody Error body.
func (p *grpcErr) ErrBody() error {
	return p
}

// Error  Error() interface method.
func (p *grpcErr) Error() string {
	return fmt.Sprintf(
		"Error Title: %s - Error Status: %d - Error Detail: %s",
		p.Title,
		p.Status,
		p.Detail,
	)
}

func (p *grpcErr) GetStatus() codes.Code {
	return p.Status
}

func (p *grpcErr) SetStatus(statusCode codes.Code) GrpcErr {
	p.Status = statusCode

	return p
}

func (p *grpcErr) GetTitle() string {
	return p.Title
}

func (p *grpcErr) SetTitle(title string) GrpcErr {
	p.Title = title

	return p
}

func (p *grpcErr) GetDetail() string {
	return p.Detail
}

func (p *grpcErr) SetDetail(detail string) GrpcErr {
	p.Detail = detail

	return p
}

func (p *grpcErr) GetStackTrace() string {
	return p.StackTrace
}

func (p *grpcErr) SetStackTrace(stackTrace string) GrpcErr {
	p.StackTrace = stackTrace

	return p
}

// ToGrpcResponseErr creates a gRPC error response to send grpc engine.
func (p *grpcErr) ToGrpcResponseErr() error {
	return status.Error(p.GetStatus(), p.ToJSON())
}

func (p *grpcErr) ToJSON() string {
	defaultLogger.GetLogger().Error(p.Error())
	stackTrace := p.GetStackTrace()
	fmt.Fprintln(os.Stdout, stackTrace)

	return string(p.json())
}

func (p *grpcErr) json() []byte {
	b, err := json.Marshal(&p)
	if err != nil {
		defaultLogger.GetLogger().Error(err)

		return nil
	}

	return b
}
