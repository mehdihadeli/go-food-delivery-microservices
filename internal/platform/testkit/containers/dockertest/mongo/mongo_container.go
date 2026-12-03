package mongo

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/contracts"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
)

const (
	mongoDockerTestCredential = "dockertest"
	mongoExpireSeconds        = 120
)

type mongoDockerTest struct {
	resource       *dockertest.Resource
	defaultOptions *contracts.MongoContainerOptions
}

func NewMongoDockerTest() contracts.MongoContainer {
	return &mongoDockerTest{
		defaultOptions: &contracts.MongoContainerOptions{
			Database:  "test_db",
			Port:      "27017",
			Host:      "localhost",
			UserName:  mongoDockerTestCredential,
			Password:  mongoDockerTestCredential,
			Tag:       "latest",
			ImageName: "mongo",
			Name:      "mongo-dockertest",
		},
	}
}

func (g *mongoDockerTest) PopulateContainerOptions(
	ctx context.Context,
	t *testing.T,
	options ...*contracts.MongoContainerOptions,
) (*mongodb.MongoOptions, error) {
	t.Helper()

	pool, err := dockertest.NewPool("")
	if err != nil {
		log.Fatalf("Could not connect to docker: %s", err)
	}

	runOptions := g.getRunOptions(options...)

	// pull mongodb docker image for version 5.0
	resource, err := pool.RunWithOptions(
		runOptions,
		func(config *docker.HostConfig) {
			// set AutoRemove to true so that stopped container goes away by itself
			config.AutoRemove = true
			config.RestartPolicy = docker.RestartPolicy{
				Name: "no",
			}
		},
	)
	if err != nil {
		log.Fatalf("Could not start resource (Mongo Container): %s", err)
	}

	g.resource = resource

	t.Cleanup(func() { _ = resource.Close() })

	// Tell docker to hard kill the container in 120 seconds exponential backoff-retry, because the application_exceptions in the container might not be ready to accept connections yet
	if err := resource.Expire(mongoExpireSeconds); err != nil {
		return nil, err
	}

	port, err := strconv.Atoi(
		resource.GetPort(fmt.Sprintf("%s/tcp", g.defaultOptions.Port)),
	)
	if err != nil {
		return nil, err
	}

	g.defaultOptions.HostPort = port

	go func() {
		<-ctx.Done()

		_ = resource.Close()
	}()

	mongoOptions := &mongodb.MongoOptions{
		User:     g.defaultOptions.UserName,
		Password: g.defaultOptions.Password,
		UseAuth:  false,
		Host:     g.defaultOptions.Host,
		Port:     g.defaultOptions.HostPort,
		Database: g.defaultOptions.Database,
	}

	return mongoOptions, nil
}

func (g *mongoDockerTest) Cleanup(_ context.Context) error {
	return g.resource.Close()
}

func (g *mongoDockerTest) applyOptionOverrides(option *contracts.MongoContainerOptions) {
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

func (g *mongoDockerTest) getRunOptions(
	opts ...*contracts.MongoContainerOptions,
) *dockertest.RunOptions {
	if len(opts) > 0 && opts[0] != nil {
		g.applyOptionOverrides(opts[0])
	}

	runOptions := &dockertest.RunOptions{
		Repository: g.defaultOptions.ImageName,
		Tag:        g.defaultOptions.Tag,
		Env: []string{
			"MONGO_INITDB_ROOT_USERNAME=" + g.defaultOptions.UserName,
			"MONGO_INITDB_ROOT_PASSWORD=" + g.defaultOptions.Password,
		},
		Hostname:     g.defaultOptions.Host,
		ExposedPorts: []string{g.defaultOptions.Port},
	}

	return runOptions
}
