package grpc

import (
	"context"
	"fmt"
	"net"
	"time"

	"emperror.dev/errors"
	grpcMiddleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpcRecovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	grpcCtxTags "github.com/grpc-ecosystem/go-grpc-middleware/tags"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc/handlers/otel"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc/interceptors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	googleGrpc "google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

const (
	maxConnectionIdle = 5
	gRPCTimeout       = 15
	maxConnectionAge  = 5
	gRPCTime          = 10
)

type Server interface {
	RunGrpcServer(configGrpc ...func(grpcServer *googleGrpc.Server)) error
	GracefulShutdown()
	GetCurrentGrpcServer() *googleGrpc.Server
	GrpcServiceBuilder() *ServiceBuilder
}

type grpcServer struct {
	server         *googleGrpc.Server
	config         *config.GrpcOptions
	log            logger.Logger
	serviceName    string
	serviceBuilder *ServiceBuilder
}

func NewServer(
	options *config.GrpcOptions,
	log logger.Logger,
) Server {
	unaryServerInterceptors := []googleGrpc.UnaryServerInterceptor{
		interceptors.UnaryServerInterceptor(),
		grpcCtxTags.UnaryServerInterceptor(),
		grpcRecovery.UnaryServerInterceptor(),
	}
	streamServerInterceptors := []googleGrpc.StreamServerInterceptor{
		interceptors.StreamServerInterceptor(),
	}

	s := googleGrpc.NewServer(
		// https://github.com/open-telemetry/opentelemetry-go-contrib/issues/2840
		// https://github.com/open-telemetry/opentelemetry-go-contrib/pull/3002
		// https://github.com/open-telemetry/opentelemetry-go-contrib/blob/main/instrumentation/google.golang.org/grpc/otelgrpc/doc.go
		// https://github.com/open-telemetry/opentelemetry-go-contrib/blob/main/instrumentation/google.golang.org/grpc/otelgrpc/example/server/main.go#L143C3-L143C50
		googleGrpc.StatsHandler(otelgrpc.NewServerHandler()),
		googleGrpc.StatsHandler(otel.NewServerHandler()),

		googleGrpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle: maxConnectionIdle * time.Minute,
			Timeout:           gRPCTimeout * time.Second,
			MaxConnectionAge:  maxConnectionAge * time.Minute,
			Time:              gRPCTime * time.Minute,
		}),
		// https://github.com/open-telemetry/opentelemetry-go-contrib/tree/00b796d0cdc204fa5d864ec690b2ee9656bb5cfc/instrumentation/google.golang.org/grpc/otelgrpc
		// github.com/grpc-ecosystem/go-grpc-middleware
		googleGrpc.StreamInterceptor(grpcMiddleware.ChainStreamServer(
			streamServerInterceptors...,
		)),
		googleGrpc.UnaryInterceptor(grpcMiddleware.ChainUnaryServer(
			unaryServerInterceptors...,
		)),
	)
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthServer)
	healthServer.SetServingStatus(
		options.Name,
		grpc_health_v1.HealthCheckResponse_SERVING,
	)

	return &grpcServer{
		server:         s,
		config:         options,
		log:            log,
		serviceName:    options.Name,
		serviceBuilder: NewServiceBuilder(s),
	}
}

func (s *grpcServer) RunGrpcServer(
	configGrpc ...func(grpcServer *googleGrpc.Server),
) error {
	l, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", s.config.Port)
	if err != nil {
		return errors.WrapIf(err, "net.Listen")
	}

	if len(configGrpc) > 0 {
		grpcFunc := configGrpc[0]
		if grpcFunc != nil {
			grpcFunc(s.server)
		}
	}

	if s.config.Development {
		reflection.Register(s.server)
	}

	s.log.Infof(
		"[grpcServer.RunGrpcServer] Writer gRPC server is listening on port: %s",
		s.config.Port,
	)

	err = s.server.Serve(l)
	if err != nil {
		s.log.Error(
			fmt.Sprintf(
				"[grpcServer_RunGrpcServer.Serve] grpc server serve error: %+v",
				err,
			),
		)
	}

	return err
}

func (s *grpcServer) GrpcServiceBuilder() *ServiceBuilder {
	return s.serviceBuilder
}

func (s *grpcServer) GetCurrentGrpcServer() *googleGrpc.Server {
	return s.server
}

func (s *grpcServer) GracefulShutdown() {
	s.server.Stop()
	s.server.GracefulStop()
}
