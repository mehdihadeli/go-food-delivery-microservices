package orderaggregate

// https://www.eventstore.com/blog/what-is-event-sourcing

import (
	"time"

	"github.com/goccy/go-json"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/domain"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	domainExceptions "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/domainexceptions"
	creatingorderdomainevents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1/domainevents"
	updatingshoppingcarddomainevents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/updatingshoppingcard/v1/domainevents"
	ordervalueobjects "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/valueobjects"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
	uuid "github.com/satori/go.uuid"
)

type Order struct {
	*models.EventSourcedAggregateRoot
	shopItems       []*ordervalueobjects.ShopItem
	accountEmail    string
	deliveryAddress string
	cancelReason    string
	totalPrice      float64
	deliveredTime   time.Time
	paid            bool
	submitted       bool
	completed       bool
	canceled        bool
	paymentID       uuid.UUID
	createdAt       time.Time
	updatedAt       time.Time
}

func (o *Order) NewEmptyAggregate() {
	// http://arch-stable.blogspot.com/2012/05/golang-call-inherited-constructor.html
	base := models.NewEventSourcedAggregateRoot(typeMapper.GetFullTypeName(o), o.When)
	o.EventSourcedAggregateRoot = base
}

func NewOrder(
	id uuid.UUID,
	shopItems []*ordervalueobjects.ShopItem,
	accountEmail, deliveryAddress string,
	deliveredTime time.Time,
	createdAt time.Time,
) (*Order, error) {
	order := &Order{}
	order.NewEmptyAggregate()
	order.SetID(id)

	if shopItems == nil || len(shopItems) == 0 {
		return nil, domainExceptions.NewOrderShopItemsRequiredError(
			"[Order_NewOrder] order items is required",
		)
	}

	itemsDto := shopItemDtosFromShopItems(shopItems)

	event, err := creatingorderdomainevents.NewOrderCreatedEventV1(
		id,
		itemsDto,
		accountEmail,
		deliveryAddress,
		deliveredTime,
		createdAt,
	)
	if err != nil {
		return nil, customErrors.NewDomainErrorWrap(
			err,
			"[Order_NewOrder.NewOrderCreatedEventV1] error in creating order created event",
		)
	}

	err = order.Apply(event, true)
	if err != nil {
		return nil, customErrors.NewDomainErrorWrap(
			err,
			"[Order_NewOrder.Apply] error in applying created event",
		)
	}

	return order, nil
}

func (o *Order) UpdateShoppingCard(shopItems []*ordervalueobjects.ShopItem) error {
	event, err := updatingshoppingcarddomainevents.NewShoppingCartUpdatedV1(shopItems)
	if err != nil {
		return err
	}

	err = o.Apply(event, true)
	if err != nil {
		return err
	}

	return nil
}

func (o *Order) When(event domain.IDomainEvent) error {
	switch evt := event.(type) {
	case *creatingorderdomainevents.OrderCreatedV1:
		return o.onOrderCreated(evt)

	default:
		return errors.ErrInvalidEventType
	}
}

func (o *Order) onOrderCreated(evt *creatingorderdomainevents.OrderCreatedV1) error {
	o.accountEmail = evt.AccountEmail
	o.shopItems = shopItemsFromShopItemDtos(evt.ShopItems)
	o.deliveryAddress = evt.DeliveryAddress
	o.deliveredTime = evt.DeliveredTime
	o.createdAt = evt.CreatedAt
	o.SetID(evt.GetAggregateID())

	return nil
}

func (o *Order) ShopItems() []*ordervalueobjects.ShopItem {
	return o.shopItems
}

func shopItemDtosFromShopItems(items []*ordervalueobjects.ShopItem) []*ordersdtosv1.ShopItemDto {
	dtos := make([]*ordersdtosv1.ShopItemDto, 0, len(items))
	for _, item := range items {
		dtos = append(dtos, &ordersdtosv1.ShopItemDto{
			Title:       item.Title(),
			Description: item.Description(),
			Quantity:    item.Quantity(),
			Price:       item.Price(),
		})
	}

	return dtos
}

func shopItemsFromShopItemDtos(dtos []*ordersdtosv1.ShopItemDto) []*ordervalueobjects.ShopItem {
	items := make([]*ordervalueobjects.ShopItem, 0, len(dtos))
	for _, dto := range dtos {
		items = append(items, ordervalueobjects.CreateNewShopItem(
			dto.Title,
			dto.Description,
			dto.Quantity,
			dto.Price,
		))
	}

	return items
}

func (o *Order) PaymentId() uuid.UUID {
	return o.paymentID
}

func (o *Order) AccountEmail() string {
	return o.accountEmail
}

func (o *Order) DeliveryAddress() string {
	return o.deliveryAddress
}

func (o *Order) DeliveredTime() time.Time {
	return o.deliveredTime
}

func (o *Order) CreatedAt() time.Time {
	return o.createdAt
}

func (o *Order) TotalPrice() float64 {
	return getShopItemsTotalPrice(o.shopItems)
}

func (o *Order) Paid() bool {
	return o.paid
}

func (o *Order) Submitted() bool {
	return o.submitted
}

func (o *Order) Completed() bool {
	return o.completed
}

func (o *Order) Canceled() bool {
	return o.canceled
}

func (o *Order) CancelReason() string {
	return o.cancelReason
}

func (o *Order) String() string {
	j, _ := json.Marshal(o)

	return string(j)
}

func getShopItemsTotalPrice(shopItems []*ordervalueobjects.ShopItem) float64 {
	var totalPrice float64 = 0
	for _, item := range shopItems {
		totalPrice += item.Price() * float64(item.Quantity())
	}

	return totalPrice
}
