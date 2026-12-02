package products

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/web/route"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/data/repositories"
	getProductByIdV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/gettingproductbyid/v1"
	getProductsV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/gettingproducts/v1"
	searchProductV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/searchingproduct/v1"

	"github.com/labstack/echo/v4"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"productsfx",

	// Other provides
	fx.Provide(productrepositories.NewRedisProductRepository),
	fx.Provide(productrepositories.NewMongoProductRepository),

	fx.Provide(fx.Annotate(func(catalogsServer contracts.EchoHttpServer) *echo.Group {
		var g *echo.Group
		catalogsServer.RouteBuilder().RegisterGroupFunc("/api/v1", func(v1 *echo.Group) {
			group := v1.Group("/products")
			g = group
		})

		return g
	}, fx.ResultTags(`name:"product-echo-group"`))),

	fx.Provide(
		route.AsRoute(getProductsV1.NewGetProductsEndpoint, "product-routes"),
		route.AsRoute(searchProductV1.NewSearchProductsEndpoint, "product-routes"),
		route.AsRoute(getProductByIdV1.NewGetProductByIdEndpoint, "product-routes"),
	),
)
