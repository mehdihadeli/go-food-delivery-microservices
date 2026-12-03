package searchingproductv1

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	dtoV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtosv1"
)

type SearchProductsResponseDto struct {
	Products *utils.ListResult[*dtoV1.ProductDto]
}
