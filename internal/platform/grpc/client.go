package grpc

import (
	"fmt"
	"os"
	"time"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc/handlers/otel"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultConnectionTimeout = 20 * time.Second
	connectionPollInterval   = 2 * time.Second
)

type grpcClient struct {
	conn *grpc.ClientConn
}

type Client interface {
	GetGrpcConnection() *grpc.ClientConn
	Close() error
	// WaitForAvailableConnection waiting for grpc endpoint becomes ready in the given timeout
	WaitForAvailableConnection() error
}

func NewClient(options *config.GrpcOptions) (Client, error) {
	// Grpc Client to call Grpc Server
	// https://sahansera.dev/building-grpc-client-go/
	// https://github.com/open-telemetry/opentelemetry-go-contrib/blob/df16f32df86b40077c9c90d06f33c4cdb6dd5afa/instrumentation/google.golang.org/grpc/otelgrpc/example_interceptor_test.go
	// passthrough is the default resolver of grpc.Dial, kept so the target is used as-is
	conn, err := grpc.NewClient("passthrough:///"+fmt.Sprintf("%s%s", options.Host, options.Port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		// https://github.com/open-telemetry/opentelemetry-go-contrib/blob/main/instrumentation/google.golang.org/grpc/otelgrpc/example/client/main.go#L47C3-L47C52
		// https://github.com/open-telemetry/opentelemetry-go-contrib/blob/main/instrumentation/google.golang.org/grpc/otelgrpc/doc.go
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithStatsHandler(otel.NewClientHandler()),
	)
	if err != nil {
		return nil, err
	}

	return &grpcClient{conn: conn}, nil
}

func (g *grpcClient) GetGrpcConnection() *grpc.ClientConn {
	return g.conn
}

func (g *grpcClient) Close() error {
	return g.conn.Close()
}

func (g *grpcClient) WaitForAvailableConnection() error {
	err := waitUntilConditionMet(func() bool {
		return g.conn.GetState() == connectivity.Ready
	}, defaultConnectionTimeout)

	state := g.conn.GetState()
	fmt.Fprintf(os.Stdout, "grpc state is:%s\n", state)

	return err
}

func waitUntilConditionMet(
	conditionToMet func() bool,
	timeout ...time.Duration,
) error {
	timeOutTime := defaultConnectionTimeout
	if len(timeout) > 0 {
		timeOutTime = timeout[0]
	}

	startTime := time.Now()
	timeOutExpired := false
	meet := conditionToMet()

	for !meet {
		if timeOutExpired {
			return errors.New(
				"grpc connection could not be established in the given timeout",
			)
		}

		time.Sleep(connectionPollInterval)

		meet = conditionToMet()
		timeOutExpired = time.Since(startTime) > timeOutTime
	}

	return nil
}
