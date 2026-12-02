package orderconfigurations

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/web/route"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/store"
	contracts2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	grpcServer "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc"
	echocontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/configurations/mappings"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/configurations/mediatr"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc"
	ordersservice "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto"

	"github.com/go-playground/validator"
	googleGrpc "google.golang.org/grpc"
)

type OrdersModuleConfigurator struct {
	contracts2.Application
}

func NewOrdersModuleConfigurator(
	app contracts2.Application,
) *OrdersModuleConfigurator {
	return &OrdersModuleConfigurator{
		Application: app,
	}
}

func (c *OrdersModuleConfigurator) ConfigureOrdersModule() {
	c.ResolveFunc(
		func(logger logger.Logger,
			server echocontracts.EchoHttpServer,
			orderRepository ordercontracts.OrderMongoRepository,
			orderAggregateStore store.AggregateStore[*orderaggregate.Order],
			tracer tracing.AppTracer,
		) error {
			// config Orders Mappings
			err := ordermappings.ConfigureOrdersMappings()
			if err != nil {
				return err
			}

			// config Orders Mediators
			err = ordermediatr.ConfigOrdersMediator(logger, orderRepository, orderAggregateStore, tracer)
			if err != nil {
				return err
			}

			return nil
		},
	)
}

func (c *OrdersModuleConfigurator) MapOrdersEndpoints() {
	// config Orders Http Endpoints
	c.ResolveFuncWithParamTag(func(endpoints []route.Endpoint) {
		for _, endpoint := range endpoints {
			endpoint.MapEndpoint()
		}
	}, `group:"order-routes"`,
	)

	// config Orders Grpc Endpoints
	c.ResolveFunc(
		func(ordersGrpcServer grpcServer.GrpcServer, ordersMetrics *sharedcontracts.OrdersMetrics, logger logger.Logger, validator *validator.Validate) error {
			orderGrpcService := ordergrpc.NewOrderGrpcService(logger, validator, ordersMetrics)
			ordersGrpcServer.GrpcServiceBuilder().RegisterRoutes(func(server *googleGrpc.Server) {
				ordersservice.RegisterOrdersServiceServer(server, orderGrpcService)
			})
			return nil
		},
	)
}
