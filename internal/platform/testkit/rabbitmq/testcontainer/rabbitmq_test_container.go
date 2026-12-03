package testcontainer

import (
	"context"
	"fmt"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/config"
	"github.com/moby/moby/api/types/container"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const rabbitmqDefaultCredential = "guest"

func CreatingContainerOptions(
	ctx context.Context,
	t *testing.T,
) (*config.RabbitmqHostOptions, error) {
	t.Helper()

	// https://github.com/testcontainers/testcontainers-go
	// https://dev.to/remast/go-integration-tests-using-testcontainers-9o5
	containerReq := testcontainers.ContainerRequest{
		Image: fmt.Sprintf(
			"%s:%s",
			"rabbitmq",
			"management",
		),
		ExposedPorts: []string{"5672/tcp", "15672/tcp"},
		WaitingFor: wait.ForListeningPort(
			"5672/tcp",
		),
		HostConfigModifier: func(hostConfig *container.HostConfig) {
			hostConfig.AutoRemove = true
		},
		Hostname: "localhost",
		Env: map[string]string{
			"RABBITMQ_DEFAULT_USER": rabbitmqDefaultCredential,
			"RABBITMQ_DEFAULT_PASS": rabbitmqDefaultCredential,
		},
	}

	dbContainer, err := testcontainers.GenericContainer(
		context.Background(),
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

	// get a free random host port for rabbitmq `Tcp Port`
	hostPort, err := dbContainer.MappedPort(
		ctx,
		"5672/tcp",
	)
	if err != nil {
		return nil, err
	}

	// https://github.com/michaelklishin/rabbit-hole/issues/74
	// get a free random host port for rabbitmq UI `Http Port`
	uiHTTPPort, err := dbContainer.MappedPort(
		ctx,
		"15672/tcp",
	)
	if err != nil {
		return nil, err
	}

	host, err := dbContainer.Host(ctx)
	if err != nil {
		return nil, err
	}

	option := &config.RabbitmqHostOptions{
		UserName:    rabbitmqDefaultCredential,
		Password:    rabbitmqDefaultCredential,
		HostName:    host,
		VirtualHost: "/",
		Port:        int(hostPort.Num()),
		HTTPPort:    int(uiHTTPPort.Num()),
	}

	return option, nil
}
