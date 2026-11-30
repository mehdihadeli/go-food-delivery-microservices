package updatingshoppingcardv1

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"

	uuid "github.com/satori/go.uuid"
)

type UpdateShoppingCart struct {
	OrderId   uuid.UUID                   `validate:"required"`
	ShopItems []*ordersdtosv1.ShopItemDto `validate:"required"`
}

func NewUpdateShoppingCart(orderId uuid.UUID, shopItems []*ordersdtosv1.ShopItemDto) *UpdateShoppingCart {
	return &UpdateShoppingCart{OrderId: orderId, ShopItems: shopItems}
}
