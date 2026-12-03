package rabbitmq

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/contracts"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
)

const (
	rabbitmqDockerTestCredential = "dockertest"
	rabbitmqExpireSeconds        = 120
)

type rabbitmqDockerTest struct {
	resource       *dockertest.Resource
	defaultOptions *contracts.RabbitMQContainerOptions
	logger         logger.Logger
}

func NewRabbitMQDockerTest(l logger.Logger) contracts.RabbitMQContainer {
	return &rabbitmqDockerTest{
		defaultOptions: &contracts.RabbitMQContainerOptions{
			Ports:       []string{"5672", "15672"},
			Host:        "localhost",
			VirtualHost: "",
			UserName:    rabbitmqDockerTestCredential,
			Password:    rabbitmqDockerTestCredential,
			Tag:         "management",
			ImageName:   "rabbitmq",
			Name:        "rabbitmq-dockertest",
		},
		logger: l,
	}
}

func (g *rabbitmqDockerTest) PopulateContainerOptions(
	_ context.Context,
	t *testing.T,
	options ...*contracts.RabbitMQContainerOptions,
) (*config.RabbitmqHostOptions, error) {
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
		log.Fatalf("Could not start resource (RabbitMQ Container): %s", err)
	}

	g.resource = resource

	t.Cleanup(func() { resource.Close() })

	// Tell docker to hard kill the container in 120 seconds exponential backoff-retry, because the application_exceptions in the container might not be ready to accept connections yet
	if err := resource.Expire(rabbitmqExpireSeconds); err != nil {
		return nil, err
	}

	hostPort, err := strconv.Atoi(
		resource.GetPort(fmt.Sprintf("%s/tcp", g.defaultOptions.Ports[0])),
	) // 5672
	if err != nil {
		return nil, err
	}

	httpPort, err := strconv.Atoi(
		resource.GetPort(fmt.Sprintf("%s/tcp", g.defaultOptions.Ports[1])),
	) // 15672
	if err != nil {
		return nil, err
	}

	g.defaultOptions.HostPort = hostPort
	g.defaultOptions.HTTPPort = httpPort

	var rabbitmqoptions *config.RabbitmqHostOptions

	if err = pool.Retry(func() error {
		rabbitmqoptions = &config.RabbitmqHostOptions{
			UserName:    g.defaultOptions.UserName,
			Password:    g.defaultOptions.Password,
			HostName:    g.defaultOptions.Host,
			VirtualHost: g.defaultOptions.VirtualHost,
			Port:        g.defaultOptions.HostPort,
			HTTPPort:    g.defaultOptions.HTTPPort,
		}

		return nil
	}); err != nil {
		log.Fatalf("Could not connect to docker: %s", err)

		return nil, err
	}

	return rabbitmqoptions, nil
}

func (g *rabbitmqDockerTest) Cleanup(_ context.Context) error {
	return nil
}

func (g *rabbitmqDockerTest) getRunOptions(
	opts ...*contracts.RabbitMQContainerOptions,
) *dockertest.RunOptions {
	if len(opts) > 0 && opts[0] != nil {
		g.applyOptionOverrides(opts[0])
	}

	runOptions := &dockertest.RunOptions{
		Repository: g.defaultOptions.ImageName,
		Tag:        g.defaultOptions.Tag,
		Env: []string{
			"RABBITMQ_DEFAULT_USER=" + g.defaultOptions.UserName,
			"RABBITMQ_DEFAULT_PASS=" + g.defaultOptions.Password,
		},
		Hostname:     g.defaultOptions.Host,
		ExposedPorts: g.defaultOptions.Ports,
	}

	return runOptions
}

func (g *rabbitmqDockerTest) applyOptionOverrides(option *contracts.RabbitMQContainerOptions) {
	if option.ImageName != "" {
		g.defaultOptions.ImageName = option.ImageName
	}

	if option.Host != "" {
		g.defaultOptions.Host = option.Host
	}

	if len(option.Ports) > 0 {
		g.defaultOptions.Ports = option.Ports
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
