package gettingorderbyidv1

import dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"

type GetOrderByIDResponseDto struct {
	Order *dtosV1.OrderReadDto `json:"order"`
}
