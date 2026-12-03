package redis

import (
	"context"
	"fmt"
	"testing"
	"time"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	redis2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/redis"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/contracts"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type redisTestContainers struct {
	container      testcontainers.Container
	defaultOptions *contracts.RedisContainerOptions
	logger         logger.Logger
}

const pollInterval = 2 * time.Second

func NewRedisTestContainers(l logger.Logger) contracts.RedisContainer {
	return &redisTestContainers{
		defaultOptions: &contracts.RedisContainerOptions{
			Port:      "6379/tcp",
			Host:      "localhost",
			Database:  0,
			PoolSize:  300,
			Tag:       "latest",
			ImageName: "redis",
			Name:      "redis-testcontainers",
		},
		logger: l,
	}
}

func (g *redisTestContainers) PopulateContainerOptions(
	ctx context.Context,
	t *testing.T,
	opts ...*contracts.RedisContainerOptions,
) (*redis2.Options, error) {
	t.Helper()

	// https://github.com/testcontainers/testcontainers-go
	// https://dev.to/remast/go-integration-tests-using-testcontainers-9o5
	containerReq := g.getRunOptions(opts...)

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
	hostPort, err := dbContainer.MappedPort(
		ctx,
		g.defaultOptions.Port,
	)
	if err != nil {
		return nil, err
	}

	g.defaultOptions.HostPort = int(hostPort.Num())

	host, err := dbContainer.Host(ctx)
	if err != nil {
		return nil, err
	}

	isConnectable := isConnectable(ctx, g.logger, g.defaultOptions)
	if !isConnectable {
		return g.PopulateContainerOptions(context.Background(), t, opts...)
	}

	g.container = dbContainer

	reidsOptions := &redis2.Options{
		Database: g.defaultOptions.Database,
		Host:     host,
		Port:     g.defaultOptions.HostPort,
		PoolSize: g.defaultOptions.PoolSize,
	}

	return reidsOptions, nil
}

func (g *redisTestContainers) Cleanup(ctx context.Context) error {
	if err := g.container.Terminate(ctx); err != nil {
		return errors.WrapIf(err, "failed to terminate container: %s")
	}

	return nil
}

func (g *redisTestContainers) applyOptionOverrides(option *contracts.RedisContainerOptions) {
	if option.ImageName != "" {
		g.defaultOptions.ImageName = option.ImageName
	}

	if option.Host != "" {
		g.defaultOptions.Host = option.Host
	}

	if option.Port != "" {
		g.defaultOptions.Port = option.Port
	}

	if option.Tag != "" {
		g.defaultOptions.Tag = option.Tag
	}
}

func (g *redisTestContainers) getRunOptions(
	opts ...*contracts.RedisContainerOptions,
) testcontainers.ContainerRequest {
	if len(opts) > 0 && opts[0] != nil {
		g.applyOptionOverrides(opts[0])
	}

	containerReq := testcontainers.ContainerRequest{
		Image: fmt.Sprintf(
			"%s:%s",
			g.defaultOptions.ImageName,
			g.defaultOptions.Tag,
		),
		ExposedPorts: []string{g.defaultOptions.Port},
		WaitingFor: wait.ForListeningPort(g.defaultOptions.Port).
			WithPollInterval(pollInterval),
		Hostname: g.defaultOptions.Host,
		Env:      map[string]string{},
	}

	return containerReq
}

func isConnectable(
	ctx context.Context,
	l logger.Logger,
	options *contracts.RedisContainerOptions,
) bool {
	redisClient := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", options.Host, options.HostPort),
	})

	defer redisClient.Close()

	err := redisClient.Ping(ctx).Err()
	if err != nil {
		// we should not use `t.Error` or `t.Errorf` for logging errors because it will `fail` our test at the end and, we just should use logs without error like log.Error (not log.Fatal)
		l.Errorf(
			"Error in creating redis connection with %s:%d",
			options.Host,
			options.HostPort,
		)

		return false
	}

	l.Infof(
		"Opened redis connection on host: %s:%d",
		options.Host,
		options.HostPort,
	)

	return true
}
