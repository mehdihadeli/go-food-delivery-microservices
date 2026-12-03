package eventstoredb

import (
	"context"
	"fmt"
	"testing"
	"time"

	"emperror.dev/errors"
	"github.com/EventStore/EventStore-Client-Go/esdb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/contracts"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// portPollInterval is how often the container readiness check probes the port.
const (
	portPollInterval = 2 * time.Second
	envTrue          = "true"
)

type eventstoredbTestContainers struct {
	container      testcontainers.Container
	defaultOptions *contracts.EventstoreDBContainerOptions
	logger         logger.Logger
}

func NewEventstoreDBTestContainers(l logger.Logger) contracts.EventstoreDBContainer {
	return &eventstoredbTestContainers{
		defaultOptions: &contracts.EventstoreDBContainerOptions{
			Ports:   []string{"2113/tcp", "1113/tcp"},
			Host:    "localhost",
			TCPPort: 1113,
			// HTTP is the primary protocol for EventStoreDB. It is used in gRPC communication and HTTP APIs (management, gossip and diagnostics).
			HTTPPort: 2113,
			// EventStore-Client-Go v1.0.2 does not receive live events from the 23.x/24.x
			// servers: catch-up works but events appended after the subscription is
			// established are never pushed, so projections silently never run. Keep the
			// server on the 21.10 LTS line, which is also what the docker-compose
			// infrastructure uses.
			Tag:       "21.10.8-buster-slim",
			ImageName: "eventstore/eventstore",
			Name:      "eventstoredb-testcontainers",
		},
		logger: l,
	}
}

func (g *eventstoredbTestContainers) PopulateContainerOptions(
	ctx context.Context,
	t *testing.T,
	options ...*contracts.EventstoreDBContainerOptions,
) (*config.EventStoreDbOptions, error) {
	t.Helper()

	containerReq := g.getRunOptions(options...)

	dbContainer, err := testcontainers.GenericContainer(
		ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: containerReq,
			Started:          true,
		})
	if err != nil {
		return nil, err
	}

	// Clean up the container after the test is complete. Termination is
	// best effort here: an already removed container must not fail the test.
	testcontainers.CleanupContainer(t, dbContainer)

	// get a free random host port for http and grpc port for eventstoredb
	httpPort, err := dbContainer.MappedPort(ctx, g.defaultOptions.Ports[0])
	if err != nil {
		return nil, err
	}

	g.defaultOptions.HTTPPort = int(httpPort.Num())
	g.logger.Infof("eventstoredb http and grpc port is: %d", httpPort.Num())

	// get a free random host port for tcp port eventstoredb
	tcpPort, err := dbContainer.MappedPort(ctx, g.defaultOptions.Ports[1])
	if err != nil {
		return nil, err
	}

	g.defaultOptions.TCPPort = int(tcpPort.Num())

	host, err := dbContainer.Host(ctx)
	if err != nil {
		return nil, err
	}

	g.container = dbContainer

	option := &config.EventStoreDbOptions{
		Host:     host,
		TCPPort:  g.defaultOptions.TCPPort,
		HTTPPort: g.defaultOptions.HTTPPort,
	}

	return option, nil
}

func (g *eventstoredbTestContainers) Start(
	ctx context.Context,
	t *testing.T,
	options ...*contracts.EventstoreDBContainerOptions,
) (*esdb.Client, error) {
	t.Helper()

	eventstoredbOptions, err := g.PopulateContainerOptions(ctx, t, options...)
	if err != nil {
		return nil, err
	}

	return eventstroredb.NewEventStoreDB(eventstoredbOptions)
}

func (g *eventstoredbTestContainers) Cleanup(ctx context.Context) error {
	if err := g.container.Terminate(ctx); err != nil {
		return errors.WrapIf(err, "failed to terminate container: %s")
	}

	return nil
}

func (g *eventstoredbTestContainers) getRunOptions(
	opts ...*contracts.EventstoreDBContainerOptions,
) testcontainers.ContainerRequest {
	if len(opts) > 0 && opts[0] != nil {
		g.applyOptionOverrides(opts[0])
	}

	containerReq := testcontainers.ContainerRequest{
		Image:        fmt.Sprintf("%s:%s", g.defaultOptions.ImageName, g.defaultOptions.Tag),
		ExposedPorts: g.defaultOptions.Ports,
		WaitingFor: wait.ForListeningPort(g.defaultOptions.Ports[0]).
			WithPollInterval(portPollInterval),
		Hostname: g.defaultOptions.Host,
		// we use `EVENTSTORE_IN_MEM` for use eventstoredb in-memory mode in tests
		// EVENTSTORE_ENABLE_EXTERNAL_TCP is deliberately absent: it is only needed by the
		// legacy TCP interface, and the client talks gRPC over the HTTP port, so nothing
		// needs 1113.
		Env: map[string]string{
			"EVENTSTORE_START_STANDARD_PROJECTIONS": "false",
			"EVENTSTORE_INSECURE":                   envTrue,
			"EVENTSTORE_ENABLE_ATOM_PUB_OVER_HTTP":  envTrue,
			"EVENTSTORE_MEM_DB":                     envTrue,
		},
	}

	return containerReq
}

func (g *eventstoredbTestContainers) applyOptionOverrides(option *contracts.EventstoreDBContainerOptions) {
	if option.ImageName != "" {
		g.defaultOptions.ImageName = option.ImageName
	}

	if option.Host != "" {
		g.defaultOptions.Host = option.Host
	}

	if len(option.Ports) > 0 {
		g.defaultOptions.Ports = option.Ports
	}

	if option.Tag != "" {
		g.defaultOptions.Tag = option.Tag
	}
}
