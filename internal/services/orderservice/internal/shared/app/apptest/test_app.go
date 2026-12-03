package apptest

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/EventStore/EventStore-Client-Go/esdb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/store"
	config4 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc"
	config3 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/bus"
	config2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/testcontainer/eventstoredb"
	mongo2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/testcontainer/mongo"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/testcontainer/rabbitmq"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/testcontainer/redis"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/config"
	orderaggregate "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
	ordersconfigurations "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/configurations/orders"
	ordersService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/mongo"
)

type TestApp struct{}

type TestAppResult struct {
	Cfg                  *config.Config
	Bus                  bus.RabbitmqBus
	Container            contracts.Container
	Logger               logger.Logger
	RabbitmqOptions      *config2.RabbitmqOptions
	EchoHTTPOptions      *config3.EchoHTTPOptions
	EventStoreDbOptions  *config4.EventStoreDbOptions
	OrderMongoRepository ordercontracts.OrderMongoRepository
	OrderAggregateStore  store.AggregateStore[*orderaggregate.Order]
	OrdersServiceClient  ordersService.OrdersServiceClient
	MongoClient          *mongo.Client
	EsdbClient           *esdb.Client
	MongoDbOptions       *mongodb.MongoOptions
	GrpcClient           grpc.Client
}

func NewTestApp() *TestApp {
	return &TestApp{}
}

func (a *TestApp) Run(t *testing.T) (result *TestAppResult) {
	lifetimeCtx := context.Background()

	// ref: https://github.com/uber-go/fx/blob/master/app_test.go
	appBuilder := NewOrdersTestApplicationBuilder(t)
	appBuilder.ProvideModule(ordersconfigurations.OrderServiceModule)

	appBuilder.Decorate(rabbitmq.ContainerOptionsDecorator(lifetimeCtx, t))
	appBuilder.Decorate(eventstoredb.ContainerOptionsDecorator(lifetimeCtx, t))
	appBuilder.Decorate(mongo2.ContainerOptionsDecorator(lifetimeCtx, t))
	appBuilder.Decorate(redis.ContainerOptionsDecorator(lifetimeCtx, t))

	testApp := appBuilder.Build()

	testApp.ConfigureOrders()

	testApp.MapOrdersEndpoints()

	testApp.ResolveFunc(
		func(
			cfg *config.Config,
			bus bus.RabbitmqBus,
			logger logger.Logger,
			rabbitmqOptions *config2.RabbitmqOptions,
			echoOptions *config3.EchoHTTPOptions,
			grpcClient grpc.Client,
			eventStoreDbOptions *config4.EventStoreDbOptions,
			orderMongoRepository ordercontracts.OrderMongoRepository,
			orderAggregateStore store.AggregateStore[*orderaggregate.Order],
			mongoClient *mongo.Client,
			esdbClient *esdb.Client,
			mongoDbOptions *mongodb.MongoOptions,
		) {
			result = &TestAppResult{
				Bus:                  bus,
				Cfg:                  cfg,
				Container:            testApp,
				Logger:               logger,
				RabbitmqOptions:      rabbitmqOptions,
				MongoClient:          mongoClient,
				MongoDbOptions:       mongoDbOptions,
				EchoHTTPOptions:      echoOptions,
				EsdbClient:           esdbClient,
				EventStoreDbOptions:  eventStoreDbOptions,
				OrderMongoRepository: orderMongoRepository,
				OrderAggregateStore:  orderAggregateStore,
				OrdersServiceClient: ordersService.NewOrdersServiceClient(
					grpcClient.GetGrpcConnection(),
				),
				GrpcClient: grpcClient,
			}
		},
	)

	// we need a longer timout for up and running our testcontainers
	duration := time.Second * 300

	// short timeout for handling start hooks and setup dependencies
	startCtx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	err := testApp.Start(startCtx)
	if err != nil {
		t.Errorf("Error starting, err: %v", err)
		os.Exit(1)
	}

	//// waiting for grpc endpoint becomes ready in the given timeout
	// err = result.GrpcClient.WaitForAvailableConnection()
	//require.NoError(t, err)

	t.Cleanup(func() {
		// short timeout for handling stop hooks
		stopCtx, cancel := context.WithTimeout(context.Background(), duration)
		defer cancel()

		err = testApp.Stop(stopCtx)
		require.NoError(t, err)
	})

	return result
}
