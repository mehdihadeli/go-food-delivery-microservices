package gettingproductsv1

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
)

// Ref: https://golangbot.com/inheritance/

type GetProducts struct {
	*utils.ListQuery
}

func NewGetProducts(query *utils.ListQuery) (*GetProducts, error) {
	return &GetProducts{ListQuery: query}, nil
}
