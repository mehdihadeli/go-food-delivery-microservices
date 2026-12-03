package apptest

import (
	"context"
	"testing"
	"time"

	fxcontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc"
	config3 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	contracts2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/migration/contracts"
	gormPostgres "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/bus"
	config2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/testcontainer/gorm"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/testcontainer/rabbitmq"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/config"
	productContracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/productcontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/configurations/catalogs"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/data/dbcontext"
	productsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/grpc/genproto"
	"github.com/stretchr/testify/require"
	gorm2 "gorm.io/gorm"
)

type TestApp struct{}

// the testcontainers need a longer timeout to start up.
const appStartupTimeout = 300 * time.Second

type TestAppResult struct {
	Cfg                     *config.AppOptions
	Bus                     bus.RabbitmqBus
	Container               fxcontracts.Container
	Logger                  logger.Logger
	RabbitmqOptions         *config2.RabbitmqOptions
	EchoHTTPOptions         *config3.EchoHTTPOptions
	GormOptions             *gormPostgres.GormOptions
	Gorm                    *gorm2.DB
	ProductServiceClient    productsService.ProductsServiceClient
	GrpcClient              grpc.Client
	PostgresMigrationRunner contracts2.PostgresMigrationRunner
	CatalogsDBContext       *dbcontext.CatalogsGormDBContext
	ProductRepository       productContracts.ProductRepository
}

func NewTestApp() *TestApp {
	return &TestApp{}
}

func (a *TestApp) Run(t *testing.T) (result *TestAppResult) {
	t.Helper()

	lifetimeCtx := context.Background()

	// ref: https://github.com/uber-go/fx/blob/master/app_test.go
	appBuilder := NewCatalogsWriteTestApplicationBuilder(t)
	appBuilder.ProvideModule(catalogs.ServiceModule())

	appBuilder.Decorate(
		rabbitmq.ContainerOptionsDecorator(lifetimeCtx, t),
	)
	appBuilder.Decorate(gorm.ContainerOptionsDecorator(lifetimeCtx, t))

	testApp := appBuilder.Build()

	err := testApp.ConfigureCatalogs()
	if err != nil {
		testApp.Logger().Fatalf("Error in ConfigureCatalogs, %s", err)
	}

	err = testApp.MapCatalogsEndpoints()
	if err != nil {
		testApp.Logger().Fatalf("Error in MapCatalogsEndpoints, %s", err)
	}

	testApp.ResolveFunc(
		func(cfg *config.AppOptions,
			bus bus.RabbitmqBus,
			logger logger.Logger,
			rabbitmqOptions *config2.RabbitmqOptions,
			gormOptions *gormPostgres.GormOptions,
			gorm *gorm2.DB,
			catalogsDBContext *dbcontext.CatalogsGormDBContext,
			echoOptions *config3.EchoHTTPOptions,
			grpcClient grpc.Client,
			postgresMigrationRunner contracts2.PostgresMigrationRunner,
			productRepository productContracts.ProductRepository,
		) {
			grpcConnection := grpcClient.GetGrpcConnection()

			result = &TestAppResult{
				Bus:                     bus,
				Cfg:                     cfg,
				Container:               testApp,
				Logger:                  logger,
				RabbitmqOptions:         rabbitmqOptions,
				GormOptions:             gormOptions,
				Gorm:                    gorm,
				CatalogsDBContext:       catalogsDBContext,
				EchoHTTPOptions:         echoOptions,
				PostgresMigrationRunner: postgresMigrationRunner,
				ProductRepository:       productRepository,
				ProductServiceClient: productsService.NewProductsServiceClient(
					grpcConnection,
				),
				GrpcClient: grpcClient,
			}
		},
	)
	// we need a longer timout for up and running our testcontainers
	duration := appStartupTimeout

	// short timeout for handling start hooks and setup dependencies
	startCtx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	err = testApp.Start(startCtx)
	if err != nil {
		t.Fatalf("Error starting, err: %v", err)
	}

	// waiting for grpc endpoint becomes ready in the given timeout
	err = result.GrpcClient.WaitForAvailableConnection()
	require.NoError(t, err)

	t.Cleanup(func() {
		// short timeout for handling stop hooks
		stopCtx, cancel := context.WithTimeout(context.Background(), duration)
		defer cancel()

		err = testApp.Stop(stopCtx)
		require.NoError(t, err)
	})

	return result
}
