package orderprojections

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/producer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/projection"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1/domainevents"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1/integrationevents"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/readmodels"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"

	"emperror.dev/errors"
	attribute2 "go.opentelemetry.io/otel/attribute"
)

type mongoOrderProjection struct {
	mongoOrderRepository ordercontracts.OrderMongoRepository
	rabbitmqProducer     producer.Producer
	logger               logger.Logger
	tracer               tracing.AppTracer
}

func NewMongoOrderProjection(
	mongoOrderRepository ordercontracts.OrderMongoRepository,
	rabbitmqProducer producer.Producer,
	logger logger.Logger,
	tracer tracing.AppTracer,
) projection.IProjection {
	return &mongoOrderProjection{
		mongoOrderRepository: mongoOrderRepository,
		rabbitmqProducer:     rabbitmqProducer,
		logger:               logger,
		tracer:               tracer,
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
	span.SetAttributes(attribute2.String("OrderId", evt.OrderId.String()))
	defer span.End()

	items, err := mapper.Map[[]*orderreadmodels.ShopItemReadModel](evt.ShopItems)
	if err != nil {
		return errors.WrapIf(
			err,
			"[mongoOrderProjection_onOrderCreated.Map] error in mapping shopItems",
		)
	}

	orderRead := orderreadmodels.NewOrderReadModel(
		evt.OrderId,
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

	orderReadDto, err := mapper.Map[*ordersdtosv1.OrderReadDto](orderRead)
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
			orderCreatedEvent.MessageId,
		),
		logger.Fields{"MessageId": orderCreatedEvent.MessageId, "Id": orderCreatedEvent.OrderId},
	)

	m.logger.Infow(
		fmt.Sprintf(
			"[mongoOrderProjection.onOrderCreated] order with id '%s' created",
			orderCreatedEvent.Id,
		),
		logger.Fields{"Id": orderRead.Id, "MessageId": orderCreatedEvent.MessageId},
	)

	return nil
}
