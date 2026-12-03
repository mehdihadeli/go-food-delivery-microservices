package updatingshoppingcardv1

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
	uuid "github.com/satori/go.uuid"
)

type UpdateShoppingCart struct {
	OrderID   uuid.UUID                   `validate:"required"`
	ShopItems []*ordersdtosv1.ShopItemDto `validate:"required"`
}

func NewUpdateShoppingCart(orderID uuid.UUID, shopItems []*ordersdtosv1.ShopItemDto) *UpdateShoppingCart {
	return &UpdateShoppingCart{OrderID: orderID, ShopItems: shopItems}
}
