package orderaggregate

// https://www.eventstore.com/blog/what-is-event-sourcing

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/domain"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	domainExceptions "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/domainexceptions"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1/domainevents"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/updatingshoppingcard/v1/domainevents"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/valueobjects"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"

	"github.com/goccy/go-json"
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
	paymentId       uuid.UUID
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
	order.SetId(id)

	if shopItems == nil || len(shopItems) == 0 {
		return nil, domainExceptions.NewOrderShopItemsRequiredError(
			"[Order_NewOrder] order items is required",
		)
	}

	itemsDto, err := mapper.Map[[]*ordersdtosv1.ShopItemDto](shopItems)
	if err != nil {
		return nil, customErrors.NewDomainErrorWrap(
			err,
			"[Order_NewOrder.Map] error in the mapping []ShopItems to []ShopItemsDto",
		)
	}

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
		return errors.InvalidEventTypeError
	}
}

func (o *Order) onOrderCreated(evt *creatingorderdomainevents.OrderCreatedV1) error {
	items, err := mapper.Map[[]*ordervalueobjects.ShopItem](evt.ShopItems)
	if err != nil {
		return err
	}

	o.accountEmail = evt.AccountEmail
	o.shopItems = items
	o.deliveryAddress = evt.DeliveryAddress
	o.deliveredTime = evt.DeliveredTime
	o.createdAt = evt.CreatedAt
	o.SetId(evt.GetAggregateId()) // o.SetId(evt.Id)

	return nil
}

func (o *Order) ShopItems() []*ordervalueobjects.ShopItem {
	return o.shopItems
}

func (o *Order) PaymentId() uuid.UUID {
	return o.paymentId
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
