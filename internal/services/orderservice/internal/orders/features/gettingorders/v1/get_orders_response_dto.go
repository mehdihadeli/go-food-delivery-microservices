package gettingordersv1

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
)

type GetOrdersResponseDto struct {
	Orders *utils.ListResult[*ordersdtosv1.OrderReadDto]
}
