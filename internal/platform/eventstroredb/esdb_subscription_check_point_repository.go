package eventstroredb

import (
	"context"
	"fmt"
	"io"
	"time"

	"emperror.dev/errors"
	"github.com/EventStore/EventStore-Client-Go/esdb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/events"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

type esdbSubscriptionCheckpointRepository struct {
	client        *esdb.Client
	log           logger.Logger
	esdbSerilizer *EsdbSerializer
}

type CheckpointStored struct {
	Position       uint64
	SubscriptionID string `json:"SubscriptionId"`
	CheckpointAt   time.Time
	*events.Event
}

func NewEsdbSubscriptionCheckpointRepository(
	client *esdb.Client,
	log logger.Logger,
	esdbSerializer *EsdbSerializer,
) contracts.SubscriptionCheckpointRepository {
	return &esdbSubscriptionCheckpointRepository{
		client:        client,
		log:           log,
		esdbSerilizer: esdbSerializer,
	}
}

func (e *esdbSubscriptionCheckpointRepository) Load(
	ctx context.Context,
	subscriptionID string,
) (uint64, error) {
	streamName := getCheckpointStreamName(subscriptionID)

	stream, err := e.client.ReadStream(
		ctx,
		streamName,
		esdb.ReadStreamOptions{
			Direction: esdb.Backwards,
			From:      esdb.End{},
		}, 1)

	if errors.Is(err, esdb.ErrStreamNotFound) {
		return 0, nil
	} else if err != nil {
		return 0, errors.WrapIf(err, "db.ReadStream")
	}

	event, err := stream.Recv()

	if errors.Is(err, esdb.ErrStreamNotFound) {
		return 0, errors.WrapIf(err, "stream.Recv")
	}

	if errors.Is(err, io.EOF) {
		return 0, nil
	}

	if err != nil {
		return 0, errors.WrapIf(err, "stream.Recv")
	}

	deserialized, _, err := e.esdbSerilizer.DeserializeObject(event)
	if err != nil {
		return 0, err
	}

	v, ok := deserialized.(*CheckpointStored)
	if !ok {
		return 0, nil
	}

	stream.Close()

	return v.Position, nil
}

func (e *esdbSubscriptionCheckpointRepository) Store(
	ctx context.Context,
	subscriptionID string,
	position uint64,
) error {
	checkpoint := &CheckpointStored{
		SubscriptionID: subscriptionID,
		Position:       position,
		CheckpointAt:   time.Now(),
		Event:          events.NewEvent(typeMapper.GetTypeName(&CheckpointStored{})),
	}
	streamName := getCheckpointStreamName(subscriptionID)

	eventData, err := e.esdbSerilizer.SerializeObject(checkpoint, nil)
	if err != nil {
		return errors.WrapIf(err, "esdbSerilizer.Serialize")
	}

	_, err = e.client.AppendToStream(
		ctx,
		streamName,
		esdb.AppendToStreamOptions{ExpectedRevision: esdb.StreamExists{}},
		*eventData,
	)

	if errors.Is(err, esdb.ErrWrongExpectedStreamRevision) {
		streamMeta := esdb.StreamMetadata{}
		streamMeta.SetMaxCount(1)

		// WrongExpectedVersionException means that stream did not exist
		// Set the checkpoint stream to have at most 1 event
		// using stream metadata $maxCount property
		_, err := e.client.SetStreamMetadata(
			ctx,
			streamName,
			esdb.AppendToStreamOptions{ExpectedRevision: esdb.NoStream{}},
			streamMeta)
		if err != nil {
			return errors.WrapIf(err, "client.SetStreamMetadata")
		}

		// append event again expecting stream to not exist
		_, err = e.client.AppendToStream(
			ctx,
			streamName,
			esdb.AppendToStreamOptions{ExpectedRevision: esdb.NoStream{}},
			*eventData,
		)
		if err != nil {
			return err
		}
	} else {
		return err
	}

	return nil
}

func getCheckpointStreamName(subscriptionID string) string {
	return fmt.Sprintf("$cehckpoint_stream_%s", subscriptionID)
}
