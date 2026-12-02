package gettingproductsv1

import "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"

// Ref: https://golangbot.com/inheritance/

type GetProducts struct {
	*utils.ListQuery
}

func NewGetProducts(query *utils.ListQuery) *GetProducts {
	return &GetProducts{ListQuery: query}
}
