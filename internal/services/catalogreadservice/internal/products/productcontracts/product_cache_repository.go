package productcontracts

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productmodels"
)

type ProductCacheRepository interface {
	PutProduct(ctx context.Context, key string, product *productmodels.Product) error
	GetProductByID(ctx context.Context, key string) (*productmodels.Product, error)
	DeleteProduct(ctx context.Context, key string) error
	DeleteAllProducts(ctx context.Context) error
}
