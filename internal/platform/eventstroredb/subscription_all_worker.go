package eventstroredb

import (
	"context"
	"fmt"
	"time"

	"emperror.dev/errors"
	"github.com/EventStore/EventStore-Client-Go/esdb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/projection"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	"github.com/mehdihadeli/go-mediatr"
)

type esdbSubscriptionAllWorker struct {
	db                               *esdb.Client
	cfg                              *config.EventStoreDbOptions
	log                              logger.Logger
	subscriptionOption               *EventStoreDBSubscriptionToAllOptions
	esdbSerializer                   *EsdbSerializer
	subscriptionCheckpointRepository contracts.SubscriptionCheckpointRepository
	subscriptionID                   string
	projectionPublisher              projection.IProjectionPublisher
}

type EsdbSubscriptionAllWorker interface {
	SubscribeAll(
		ctx context.Context,
		subscriptionOption *EventStoreDBSubscriptionToAllOptions,
	) error
}

type EventStoreDBSubscriptionToAllOptions struct {
	SubscriptionID              string
	FilterOptions               *esdb.SubscriptionFilter
	Credentials                 *esdb.Credentials
	ResolveLinkTos              bool
	IgnoreDeserializationErrors bool
	Prefix                      string
}

func NewEsdbSubscriptionAllWorker(
	log logger.Logger,
	db *esdb.Client,
	cfg *config.EventStoreDbOptions,
	esdbSerializer *EsdbSerializer,
	subscriptionRepository contracts.SubscriptionCheckpointRepository,
	projectionBuilderFunc ProjectionBuilderFuc,
) EsdbSubscriptionAllWorker {
	builder := NewProjectionsBuilder()
	if projectionBuilderFunc != nil {
		projectionBuilderFunc(builder)
	}

	projectionConfigurations := builder.Build()
	projectionPublisher := es.NewProjectionPublisher(projectionConfigurations.Projections)

	return &esdbSubscriptionAllWorker{
		db:                               db,
		cfg:                              cfg,
		log:                              log,
		esdbSerializer:                   esdbSerializer,
		subscriptionCheckpointRepository: subscriptionRepository,
		projectionPublisher:              projectionPublisher,
	}
}

func (s *esdbSubscriptionAllWorker) SubscribeAll(
	ctx context.Context,
	subscriptionOption *EventStoreDBSubscriptionToAllOptions,
) error {
	if subscriptionOption.SubscriptionID == "" {
		subscriptionOption.SubscriptionID = "defaultLogger"
	}

	if subscriptionOption.FilterOptions == nil {
		subscriptionOption.FilterOptions = esdb.ExcludeSystemEventsFilter()
	}

	s.subscriptionOption = subscriptionOption
	s.subscriptionID = subscriptionOption.SubscriptionID

	s.log.Info(fmt.Sprintf("starting subscription to all '%s'.", subscriptionOption.SubscriptionID))

	checkpoint, err := s.subscriptionCheckpointRepository.Load(
		ctx,
		subscriptionOption.SubscriptionID,
	)
	if err != nil {
		return err
	}

	options := esdb.SubscribeToAllOptions{
		ResolveLinkTos:     subscriptionOption.ResolveLinkTos,
		Authenticated:      subscriptionOption.Credentials,
		Filter:             subscriptionOption.FilterOptions,
		From:               subscriptionStartPosition(checkpoint),
		CheckpointInterval: 1,
	}
	// https://developers.eventstore.com/clients/grpc/subscriptions.html#subscribing-to-all-1
	// https://github.com/EventStore/EventStore-Client-Go/blob/master/samples/subscribingToStream.go#L113
	// https://developers.eventstore.com/clients/grpc/subscriptions.html#handling-subscription-drops
	for {
		stream, err := s.db.SubscribeToAll(ctx, options)
		if err != nil {
			time.Sleep(1 * time.Second)

			continue
		}

		s.log.Info(
			fmt.Sprintf("subscription to all '%s' started.", subscriptionOption.SubscriptionID),
		)

		if err := s.consumeSubscription(ctx, stream, &options); err != nil {
			return err
		}

		// context canceled or deadlined
		<-ctx.Done()
		time.Sleep(1 * time.Second)

		return ctx.Err()
	}
}

func subscriptionStartPosition(checkpoint uint64) esdb.AllPosition {
	if checkpoint == 0 {
		return esdb.Start{}
	}

	return esdb.Position{
		Commit:  checkpoint,
		Prepare: checkpoint,
	}
}

func (s *esdbSubscriptionAllWorker) consumeSubscription(
	ctx context.Context,
	stream *esdb.Subscription,
	options *esdb.SubscribeToAllOptions,
) error {
	for {
		event := stream.Recv()

		if event.SubscriptionDropped != nil {
			s.log.Errorf(
				"subscription to all '%s' dropped: %s",
				s.subscriptionID,
				event.SubscriptionDropped.Error,
			)
			stream.Close()

			return nil
		}

		if event.EventAppeared != nil {
			streamID := event.EventAppeared.OriginalEvent().StreamID
			revision := event.EventAppeared.OriginalEvent().EventNumber
			s.log.Info(
				fmt.Sprintf(
					"event appeared in subscription to all '%s'. streamId: %s, revision: %d",
					s.subscriptionID,
					streamID,
					revision,
				),
			)

			options.From = event.EventAppeared.OriginalEvent().Position

			// handles the event...
			if err := s.handleEvent(ctx, event.EventAppeared); err != nil {
				return err
			}
		}
	}
}

func (s *esdbSubscriptionAllWorker) handleEvent(
	ctx context.Context,
	resolvedEvent *esdb.ResolvedEvent,
) error {
	if s.isCheckpointEvent(resolvedEvent) || s.isEventWithEmptyData(resolvedEvent) {
		return nil
	}

	streamEvent, err := s.esdbSerializer.ResolvedEventToStreamEvent(resolvedEvent)
	if err != nil {
		// an event this service does not know about (a system event or an event of
		// another bounded context) must not tear down the whole subscription,
		// otherwise a single unknown event stops every projection forever.
		if s.subscriptionOption.IgnoreDeserializationErrors {
			s.log.Warnf(
				"failed to convert resolved event `%s` to stream event, skipping: %v",
				resolvedEvent.Event.EventType,
				err,
			)

			return nil
		}

		return errors.WrapIf(err, "failed to convert resolved event to stream event")
	}

	// publish to internal event bus - for handling event and project it manually tp corresponding read model
	err = mediatr.Publish(ctx, streamEvent)
	if err != nil {
		return errors.WrapIf(
			err,
			"failed to publish stream event for the mediatr (internal event bus for handling event)",
		)
	}

	// publish to projection publisher
	err = s.projectionPublisher.Publish(ctx, streamEvent)
	if err != nil {
		return errors.WrapIf(err, "failed to publish stream event in the handle event")
	}

	err = s.subscriptionCheckpointRepository.Store(
		ctx,
		s.subscriptionID,
		resolvedEvent.Event.Position.Commit,
	)
	if err != nil {
		return errors.WrapIf(err, "failed to store subscription checkpoint")
	}

	return nil
}

func (s *esdbSubscriptionAllWorker) isEventWithEmptyData(resolvedEvent *esdb.ResolvedEvent) bool {
	if len(resolvedEvent.Event.Data) != 0 {
		return false
	}

	s.log.Info("event with empty data received")

	return true
}

func (s *esdbSubscriptionAllWorker) isCheckpointEvent(resolvedEvent *esdb.ResolvedEvent) bool {
	name := typeMapper.GetFullTypeName(CheckpointStored{})
	if resolvedEvent.Event.EventType != name {
		return false
	}

	s.log.Info("checkpoint event received - skipping")

	return true
}

// https://developers.eventstore.com/clients/grpc/subscriptions.html#handling-subscription-drops
// func (s *esdbSubscriptionAllWorker) resubscribe(ctx context.Context) {
//	for true {
//		err := s.SubscribeAll(ctx, s.subscriptionOption)
//		if err != nil {
//			s.log.Error(err)
//			time.Sleep(time.Second * 1000)
//			continue
//		}
//
//		break
//	}
//}
