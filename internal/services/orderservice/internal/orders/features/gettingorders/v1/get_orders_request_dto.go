package gettingordersv1

import "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"

type GetOrdersRequestDto struct {
	*utils.ListQuery
}
