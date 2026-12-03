package gettingordersv1

import "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"

// Ref: https://golangbot.com/inheritance/

type GetOrders struct {
	*utils.ListQuery
}

func NewGetOrders(query *utils.ListQuery) *GetOrders {
	return &GetOrders{ListQuery: query}
}
