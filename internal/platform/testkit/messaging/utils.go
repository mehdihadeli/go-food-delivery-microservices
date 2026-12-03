package messaging

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/bus"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/utils"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/hypothesis"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/messaging/consumer"
)

func ShouldProduced[T types.IMessage](
	ctx context.Context,
	messageBus bus.Bus,
	condition func(T) bool,
) hypothesis.Hypothesis[T] {
	hypo := hypothesis.ForT[T](condition)

	messageBus.IsProduced(func(message types.IMessage) {
		typ := utils.GetMessageBaseReflectType(typeMapper.GenericInstanceByT[T]())
		if utils.GetMessageBaseReflectType(message) == typ {
			m, ok := message.(T)
			if !ok {
				hypo.Test(ctx, *new(T))
			}

			hypo.Test(ctx, m)
		}
	})

	return hypo
}

func ShouldConsume[T types.IMessage](
	ctx context.Context,
	messageBus bus.Bus,
	condition func(T) bool,
) hypothesis.Hypothesis[T] {
	hypo := hypothesis.ForT[T](condition)

	messageBus.IsConsumed(func(message types.IMessage) {
		typ := utils.GetMessageBaseReflectType(typeMapper.GenericInstanceByT[T]())
		if utils.GetMessageBaseReflectType(message) == typ {
			m, ok := message.(T)
			if !ok {
				hypo.Test(ctx, *new(T))
			}

			hypo.Test(ctx, m)
		}
	})

	return hypo
}

func ShouldConsumeNewConsumer[T types.IMessage](messageBus bus.Bus) (hypothesis.Hypothesis[T], error) {
	hypo := hypothesis.ForT[T](nil)
	testConsumer := consumer.NewRabbitMQFakeTestConsumerHandlerWithHypothesis(hypo)

	err := messageBus.ConnectConsumerHandler(typeMapper.GenericInstanceByT[T](), testConsumer)
	if err != nil {
		return nil, err
	}

	return hypo, nil
}
