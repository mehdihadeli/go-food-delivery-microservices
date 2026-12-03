package mongo

import (
	"context"
	"fmt"
	"testing"
	"time"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/contracts"
	"github.com/moby/moby/api/types/container"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	connectTimeout  = 60 * time.Second
	maxConnIdleTime = 3 * time.Minute
	minPoolSize     = 20
	maxPoolSize     = 300
	pollInterval    = 2 * time.Second
	credential      = "testcontainers"
)

type mongoTestContainers struct {
	container      testcontainers.Container
	defaultOptions *contracts.MongoContainerOptions
	logger         logger.Logger
}

func NewMongoTestContainers(l logger.Logger) contracts.MongoContainer {
	return &mongoTestContainers{
		defaultOptions: &contracts.MongoContainerOptions{
			Database:  "test_db",
			Port:      "27017/tcp",
			Host:      "localhost",
			UserName:  credential,
			Password:  credential,
			Tag:       "latest",
			ImageName: "mongo",
			Name:      "mongo-testcontainer",
		},
		logger: l,
	}
}

func (g *mongoTestContainers) PopulateContainerOptions(
	ctx context.Context,
	t *testing.T,
	opts ...*contracts.MongoContainerOptions,
) (*mongodb.MongoOptions, error) {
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

	option := &mongodb.MongoOptions{
		User:     g.defaultOptions.UserName,
		Password: g.defaultOptions.Password,
		UseAuth:  false,
		Host:     host,
		Port:     g.defaultOptions.HostPort,
		Database: g.defaultOptions.Database,
	}

	return option, nil
}

func (g *mongoTestContainers) Cleanup(ctx context.Context) error {
	if err := g.container.Terminate(ctx); err != nil {
		return errors.WrapIf(err, "failed to terminate container: %s")
	}

	return nil
}

func (g *mongoTestContainers) applyOptionOverrides(option *contracts.MongoContainerOptions) {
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

func (g *mongoTestContainers) getRunOptions(
	opts ...*contracts.MongoContainerOptions,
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
		HostConfigModifier: func(hostConfig *container.HostConfig) {
			hostConfig.AutoRemove = true
		},
		Env: map[string]string{
			"MONGO_INITDB_ROOT_USERNAME": g.defaultOptions.UserName,
			"MONGO_INITDB_ROOT_PASSWORD": g.defaultOptions.Password,
		},
	}

	return containerReq
}

func isConnectable(
	ctx context.Context,
	l logger.Logger,
	mongoOptions *contracts.MongoContainerOptions,
) bool {
	uriAddress := fmt.Sprintf(
		"mongodb://%s:%s@%s:%d",
		mongoOptions.UserName,
		mongoOptions.Password,
		mongoOptions.Host,
		mongoOptions.HostPort,
	)
	opt := options.Client().ApplyURI(uriAddress).
		SetConnectTimeout(connectTimeout).
		SetMaxConnIdleTime(maxConnIdleTime).
		SetMinPoolSize(minPoolSize).
		SetMaxPoolSize(maxPoolSize)
	opt = opt.SetAuth(
		options.Credential{
			Username: mongoOptions.UserName,
			Password: mongoOptions.Password,
		},
	)

	mongoClient, err := mongo.Connect(ctx, opt)
	if err != nil {
		logError(l, mongoOptions.Host, mongoOptions.HostPort)

		return false
	}

	defer func() {
		if err := mongoClient.Disconnect(ctx); err != nil {
			l.Errorf("failed to disconnect mongodb client: %v", err)
		}
	}()

	err = mongoClient.Ping(ctx, nil)
	if err != nil {
		logError(l, mongoOptions.Host, mongoOptions.HostPort)

		return false
	}

	l.Infof(
		"Opened mongodb connection on host: %s:%d",
		mongoOptions.Host,
		mongoOptions.HostPort,
	)

	return true
}

func logError(l logger.Logger, host string, hostPort int) {
	// we should not use `t.Error` or `t.Errorf` for logging errors because it will `fail` our test at the end and, we just should use logs without error like log.Error (not log.Fatal)
	l.Errorf(
		"Error in creating mongodb connection with %s:%d", host, hostPort,
	)
}
