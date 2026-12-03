package grpc

import (
	"google.golang.org/grpc"
)

type ServiceBuilder struct {
	server *grpc.Server
}

func NewServiceBuilder(server *grpc.Server) *ServiceBuilder {
	return &ServiceBuilder{server: server}
}

func (r *ServiceBuilder) RegisterRoutes(builder func(s *grpc.Server)) *ServiceBuilder {
	builder(r.server)

	return r
}

func (r *ServiceBuilder) Build() *grpc.Server {
	return r.server
}
