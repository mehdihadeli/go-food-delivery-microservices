package postgrespxg

import (
	"context"
	"fmt"
	"testing"
	"time"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	postgres "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgrespgx"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/contracts"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// portPollInterval is how often the container readiness check probes the port.
const (
	portPollInterval         = 2 * time.Second
	testcontainersCredential = "testcontainers"
)

// https://github.com/testcontainers/testcontainers-go/issues/1359
// https://github.com/testcontainers/testcontainers-go/issues/1249
type postgresPgxTestContainers struct {
	container      testcontainers.Container
	defaultOptions *contracts.PostgresContainerOptions
	logger         logger.Logger
}

func NewPostgresPgxContainers(l logger.Logger) contracts.PostgresPgxContainer {
	return &postgresPgxTestContainers{
		defaultOptions: &contracts.PostgresContainerOptions{
			Database:  "test_db",
			Port:      "5432/tcp",
			Host:      "localhost",
			UserName:  testcontainersCredential,
			Password:  testcontainersCredential,
			Tag:       "latest",
			ImageName: "postgres",
			Name:      "postgresql-testcontainer",
		},
		logger: l,
	}
}

func (g *postgresPgxTestContainers) PopulateContainerOptions(
	ctx context.Context,
	t *testing.T,
	options ...*contracts.PostgresContainerOptions,
) (*postgres.PgxOptions, error) {
	// https://github.com/testcontainers/testcontainers-go
	// https://dev.to/remast/go-integration-tests-using-testcontainers-9o5
	containerReq := g.getRunOptions(options...)

	// TODO: Using Parallel Container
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

	// get a free random host hostPort
	hostPort, err := dbContainer.MappedPort(ctx, g.defaultOptions.Port)
	if err != nil {
		return nil, err
	}

	g.defaultOptions.HostPort = int(hostPort.Num())

	host, err := dbContainer.Host(ctx)
	if err != nil {
		return nil, err
	}

	g.container = dbContainer

	gormOptions := &postgres.PgxOptions{
		Port:     g.defaultOptions.HostPort,
		Host:     host,
		Password: g.defaultOptions.Password,
		DBName:   g.defaultOptions.Database,
		SSLMode:  false,
		User:     g.defaultOptions.UserName,
	}

	return gormOptions, nil
}

func (g *postgresPgxTestContainers) Start(
	ctx context.Context,
	t *testing.T,
	options ...*contracts.PostgresContainerOptions,
) (*postgres.Pgx, error) {
	postgresPgxOptions, err := g.PopulateContainerOptions(ctx, t, options...)
	if err != nil {
		return nil, err
	}

	db, err := postgres.NewPgx(postgresPgxOptions)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func (g *postgresPgxTestContainers) Cleanup(ctx context.Context) error {
	if err := g.container.Terminate(ctx); err != nil {
		return errors.WrapIf(err, "failed to terminate container: %s")
	}

	return nil
}

func (g *postgresPgxTestContainers) getRunOptions(
	opts ...*contracts.PostgresContainerOptions,
) testcontainers.ContainerRequest {
	if len(opts) > 0 && opts[0] != nil {
		g.applyOptionOverrides(opts[0])
	}

	containerReq := testcontainers.ContainerRequest{
		Image:        fmt.Sprintf("%s:%s", g.defaultOptions.ImageName, g.defaultOptions.Tag),
		ExposedPorts: []string{g.defaultOptions.Port},
		WaitingFor:   wait.ForListeningPort(g.defaultOptions.Port).WithPollInterval(portPollInterval),
		Hostname:     g.defaultOptions.Host,
		SkipReaper:   true,
		Env: map[string]string{
			"POSTGRES_DB":       g.defaultOptions.Database,
			"POSTGRES_PASSWORD": g.defaultOptions.Password,
			"POSTGRES_USER":     g.defaultOptions.UserName,
		},
	}

	return containerReq
}

func (g *postgresPgxTestContainers) applyOptionOverrides(option *contracts.PostgresContainerOptions) {
	if option.ImageName != "" {
		g.defaultOptions.ImageName = option.ImageName
	}

	if option.Host != "" {
		g.defaultOptions.Host = option.Host
	}

	if option.Port != "" {
		g.defaultOptions.Port = option.Port
	}

	if option.UserName != "" {
		g.defaultOptions.UserName = option.UserName
	}

	if option.Password != "" {
		g.defaultOptions.Password = option.Password
	}

	if option.Tag != "" {
		g.defaultOptions.Tag = option.Tag
	}
}
