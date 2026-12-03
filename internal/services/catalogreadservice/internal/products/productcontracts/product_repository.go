package productcontracts

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productmodels"
)

type ProductRepository interface {
	GetAllProducts(
		ctx context.Context,
		listQuery *utils.ListQuery,
	) (*utils.ListResult[*productmodels.Product], error)
	SearchProducts(
		ctx context.Context,
		searchText string,
		listQuery *utils.ListQuery,
	) (*utils.ListResult[*productmodels.Product], error)
	GetProductByID(ctx context.Context, uuid string) (*productmodels.Product, error)
	GetProductByProductID(ctx context.Context, uuid string) (*productmodels.Product, error)
	CreateProduct(ctx context.Context, product *productmodels.Product) (*productmodels.Product, error)
	UpdateProduct(ctx context.Context, product *productmodels.Product) (*productmodels.Product, error)
	DeleteProductByID(ctx context.Context, uuid string) error
}
