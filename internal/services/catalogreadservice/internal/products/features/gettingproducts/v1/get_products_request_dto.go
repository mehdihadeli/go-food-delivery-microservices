package gettingproductsv1

import "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"

type GetProductsRequestDto struct {
	*utils.ListQuery
}
