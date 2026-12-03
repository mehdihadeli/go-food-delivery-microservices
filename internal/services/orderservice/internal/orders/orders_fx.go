package orders

import (
	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/web/route"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb"
	echocontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/contracts"
	orderrepositories "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/data/repositories"
	creatingorderv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1"
	gettingorderbyidv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/gettingorderbyid/v1"
	gettingordersv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/gettingorders/v1"
	orderaggregate "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	orderprojections "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/projections"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"ordersfx",

	// Other provides
	fx.Provide(fx.Annotate(orderrepositories.NewMongoOrderReadRepository)),
	fx.Provide(orderrepositories.NewElasticOrderReadRepository),

	fx.Provide(eventstroredb.NewEventStoreAggregateStore[*orderaggregate.Order]),
	fx.Provide(fx.Annotate(func(catalogsServer echocontracts.EchoHTTPServer) *echo.Group {
		var g *echo.Group

		catalogsServer.RouteBuilder().RegisterGroupFunc("/api/v1", func(v1 *echo.Group) {
			group := v1.Group("/orders")
			g = group
		})

		return g
	}, fx.ResultTags(`name:"order-echo-group"`))),

	fx.Provide(
		route.AsRoute(creatingorderv1.NewCreteOrderEndpoint, "order-routes"),
		route.AsRoute(gettingorderbyidv1.NewGetOrderByIDEndpoint, "order-routes"),
		route.AsRoute(gettingordersv1.NewGetOrdersEndpoint, "order-routes"),
	),

	fx.Provide(
		es.AsProjection(orderprojections.NewElasticOrderProjection),
		es.AsProjection(orderprojections.NewMongoOrderProjection),
	),
)
