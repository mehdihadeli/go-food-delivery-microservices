package orderprojections

import (
	"context"
	"fmt"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/producer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/projection"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	creatingorderdomainevents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1/domainevents"
	creatingorderintegrationevents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1/integrationevents"
	orderreadmodels "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/readmodels"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
	attribute2 "go.opentelemetry.io/otel/attribute"
)

const (
	logKeyID        = "Id"
	logKeyMessageID = "MessageId"
)

type mongoOrderProjection struct {
	mongoOrderRepository ordercontracts.OrderMongoRepository
	rabbitmqProducer     producer.Producer
	logger               logger.Logger
	tracer               tracing.AppTracer
	mapper               *mapper.Mapper
}

func NewMongoOrderProjection(
	mongoOrderRepository ordercontracts.OrderMongoRepository,
	rabbitmqProducer producer.Producer,
	logger logger.Logger,
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) projection.IProjection {
	return &mongoOrderProjection{
		mongoOrderRepository: mongoOrderRepository,
		rabbitmqProducer:     rabbitmqProducer,
		logger:               logger,
		tracer:               tracer,
		mapper:               m,
	}
}

func (m mongoOrderProjection) ProcessEvent(
	ctx context.Context,
	streamEvent *models.StreamEvent,
) error {
	// Handling and projecting event to elastic read model
	switch evt := streamEvent.Event.(type) {
	case *creatingorderdomainevents.OrderCreatedV1:
		return m.onOrderCreated(ctx, evt)
	}

	return nil
}

func (m *mongoOrderProjection) onOrderCreated(
	ctx context.Context,
	evt *creatingorderdomainevents.OrderCreatedV1,
) error {
	ctx, span := m.tracer.Start(ctx, "mongoOrderProjection.onOrderCreated")
	span.SetAttributes(attribute.Object("Event", evt))

	span.SetAttributes(attribute2.String("OrderId", evt.OrderID.String()))
	defer span.End()

	items, err := mapper.Map[[]*orderreadmodels.ShopItemReadModel](m.mapper, evt.ShopItems)
	if err != nil {
		return errors.WrapIf(
			err,
			"[mongoOrderProjection_onOrderCreated.Map] error in mapping shopItems",
		)
	}

	orderRead := orderreadmodels.NewOrderReadModel(
		evt.OrderID,
		items,
		evt.AccountEmail,
		evt.DeliveryAddress,
		evt.DeliveredTime,
	)

	_, err = m.mongoOrderRepository.CreateOrder(ctx, orderRead)
	if err != nil {
		return utils.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"[mongoOrderProjection_onOrderCreated.CreateOrder] error in creating order with mongoOrderRepository",
			),
		)
	}

	orderReadDto, err := mapper.Map[*ordersdtosv1.OrderReadDto](m.mapper, orderRead)
	if err != nil {
		return utils.TraceErrStatusFromSpan(
			span,
			customErrors.NewApplicationErrorWrap(
				err,
				"[mongoOrderProjection_onOrderCreated.Map] error in mapping OrderReadDto",
			),
		)
	}

	orderCreatedEvent := creatingorderintegrationevents.NewOrderCreatedV1(orderReadDto)

	err = m.rabbitmqProducer.PublishMessage(ctx, orderCreatedEvent, nil)
	if err != nil {
		return utils.TraceErrStatusFromSpan(
			span,
			customErrors.NewApplicationErrorWrap(
				err,
				"[mongoOrderProjection_onOrderCreated.PublishMessage] error in publishing OrderCreated integration_events event",
			),
		)
	}

	m.logger.Infow(
		fmt.Sprintf(
			"[mongoOrderProjection.onOrderCreated] OrderCreated message with messageId `%s` published to the rabbitmq broker",
			orderCreatedEvent.MessageID,
		),
		logger.Fields{logKeyID: orderCreatedEvent.OrderID, logKeyMessageID: orderCreatedEvent.MessageID},
	)

	m.logger.Infow(
		fmt.Sprintf(
			"[mongoOrderProjection.onOrderCreated] order with id '%s' created",
			orderCreatedEvent.ID,
		),
		logger.Fields{logKeyID: orderRead.ID, logKeyMessageID: orderCreatedEvent.MessageID},
	)

	return nil
}
