package searchingproductv1

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productdtos"
)

type SearchProductsResponseDto struct {
	Products *utils.ListResult[*productdtos.ProductDto]
}
