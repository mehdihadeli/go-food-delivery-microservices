package creatingorderv1

import (
	customTypes "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/customtypes"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
)

// https://echo.labstack.com/guide/binding/
// https://echo.labstack.com/guide/request/
// https://github.com/go-playground/validator

// CreateOrderRequestDto validation will handle in command level.
type CreateOrderRequestDto struct {
	ShopItems       []*ordersdtosv1.ShopItemDto `json:"shopItems"`
	AccountEmail    string                      `json:"accountEmail"`
	DeliveryAddress string                      `json:"deliveryAddress"`
	DeliveryTime    customTypes.CustomTime      `json:"deliveryTime"`
}
