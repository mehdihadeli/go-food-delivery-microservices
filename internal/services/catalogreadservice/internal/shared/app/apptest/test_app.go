package apptest

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	config3 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/bus"
	config2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/redis"
	mongo2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/testcontainer/mongo"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/testcontainer/rabbitmq"
	redis2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/testcontainer/redis"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
	catalogs2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/configurations/catalogs"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/mongo"
	"go.opentelemetry.io/otel/trace"
)

type TestApp struct{}

const testContainersTimeout = 300 * time.Second

type TestAppResult struct {
	Cfg                    *config.Config
	Bus                    bus.RabbitmqBus
	Container              contracts.Container
	Logger                 logger.Logger
	RabbitmqOptions        *config2.RabbitmqOptions
	EchoHTTPOptions        *config3.EchoHTTPOptions
	MongoDbOptions         *mongodb.MongoOptions
	RedisOptions           *redis.Options
	ProductCacheRepository productcontracts.ProductCacheRepository
	ProductRepository      productcontracts.ProductRepository
	MongoClient            *mongo.Client
	Tracer                 trace.Tracer
}

func NewTestApp() *TestApp {
	return &TestApp{}
}

func (a *TestApp) Run(t *testing.T) (result *TestAppResult) {
	t.Helper()

	lifetimeCtx := context.Background()

	// ref: https://github.com/uber-go/fx/blob/master/app_test.go
	appBuilder := NewCatalogsReadTestApplicationBuilder(t)
	appBuilder.ProvideModule(catalogs2.ServiceModule())

	// replace real options with docker container options for testing
	appBuilder.Decorate(rabbitmq.ContainerOptionsDecorator(lifetimeCtx, t))
	appBuilder.Decorate(mongo2.ContainerOptionsDecorator(lifetimeCtx, t))
	appBuilder.Decorate(redis2.ContainerOptionsDecorator(lifetimeCtx, t))

	testApp := appBuilder.Build()

	testApp.ConfigureCatalogs()

	testApp.MapCatalogsEndpoints()

	testApp.ResolveFunc(
		func(cfg *config.Config,
			bus bus.RabbitmqBus,
			logger logger.Logger,
			rabbitmqOptions *config2.RabbitmqOptions,
			mongoOptions *mongodb.MongoOptions,
			redisOptions *redis.Options,
			productCacheRepository productcontracts.ProductCacheRepository,
			productRepository productcontracts.ProductRepository,
			echoOptions *config3.EchoHTTPOptions,
			mongoClient *mongo.Client,
			tracer trace.Tracer,
		) {
			result = &TestAppResult{
				Bus:                    bus,
				Cfg:                    cfg,
				Container:              testApp,
				Logger:                 logger,
				RabbitmqOptions:        rabbitmqOptions,
				MongoDbOptions:         mongoOptions,
				ProductRepository:      productRepository,
				ProductCacheRepository: productCacheRepository,
				EchoHTTPOptions:        echoOptions,
				MongoClient:            mongoClient,
				RedisOptions:           redisOptions,
				Tracer:                 tracer,
			}
		},
	)

	// we need a longer timout for up and running our testcontainers
	duration := testContainersTimeout

	// short timeout for handling start hooks and setup dependencies
	startCtx, cancel := context.WithTimeout(context.Background(), duration)
	err := testApp.Start(startCtx)

	cancel()

	if err != nil {
		t.Errorf("Error starting, err: %v", err)
		os.Exit(1)
	}

	t.Cleanup(func() {
		// short timeout for handling stop hooks
		stopCtx, cancel := context.WithTimeout(context.Background(), duration)
		defer cancel()

		err = testApp.Stop(stopCtx)
		require.NoError(t, err)
	})

	return result
}
