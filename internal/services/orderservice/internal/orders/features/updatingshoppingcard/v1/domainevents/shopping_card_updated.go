package updatingshoppingcarddomainevents

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/domain"
	ordervalueobjects "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/valueobjects"
)

type ShoppingCartUpdatedV1 struct {
	*domain.Event
	ShopItems []*ordervalueobjects.ShopItem `json:"shopItems" bson:"shopItems,omitempty"`
}

func NewShoppingCartUpdatedV1(shopItems []*ordervalueobjects.ShopItem) (*ShoppingCartUpdatedV1, error) {
	eventData := ShoppingCartUpdatedV1{ShopItems: shopItems}

	return &eventData, nil
}
