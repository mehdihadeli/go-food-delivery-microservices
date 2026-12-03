package orderrepositories

import (
	"context"
	"fmt"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	utils2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	orderreadmodels "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/readmodels"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
	uuid "github.com/satori/go.uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	attribute2 "go.opentelemetry.io/otel/attribute"
)

const (
	orderCollection             = "orders"
	ordersResultLogKey          = "OrdersResult"
	regexOptionsCaseInsensitive = "gi"
	mongoIDField                = "_id"
	mongoOrderIDField           = "orderId"
	logKeyID                    = "Id"
	spanAttrOrderID             = "OrderId"
	spanAttrID                  = "Id"
	orderFieldKey               = "Order"
)

type mongoOrderReadRepository struct {
	log          logger.Logger
	mongoOptions *mongodb.MongoOptions
	mongoClient  *mongo.Client
	tracer       tracing.AppTracer
}

func NewMongoOrderReadRepository(
	log logger.Logger,
	cfg *mongodb.MongoOptions,
	mongoClient *mongo.Client,
	tracer tracing.AppTracer,
) ordercontracts.OrderMongoRepository {
	return &mongoOrderReadRepository{
		log:          log,
		mongoOptions: cfg,
		mongoClient:  mongoClient,
		tracer:       tracer,
	}
}

func (m mongoOrderReadRepository) GetAllOrders(
	ctx context.Context,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*orderreadmodels.OrderReadModel], error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.GetAllOrders")
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	result, err := mongodb.Paginate[*orderreadmodels.OrderReadModel](ctx, listQuery, collection, nil)
	if err != nil {
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				"[mongoOrderReadRepository_GetAllOrders.Paginate] error in the paginate",
			),
		)
	}

	m.log.Infow(
		"[mongoOrderReadRepository.GetAllOrders] orders loaded",
		logger.Fields{ordersResultLogKey: result},
	)

	span.SetAttributes(attribute.Object(ordersResultLogKey, result))

	return result, nil
}

func (m mongoOrderReadRepository) SearchOrders(
	ctx context.Context,
	searchText string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*orderreadmodels.OrderReadModel], error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.SearchOrders")

	span.SetAttributes(attribute2.String("SearchText", searchText))
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	filter := bson.D{
		{Key: "$or", Value: bson.A{
			bson.D{{Key: "name", Value: primitive.Regex{Pattern: searchText, Options: regexOptionsCaseInsensitive}}},
			bson.D{
				{Key: "description", Value: primitive.Regex{Pattern: searchText, Options: regexOptionsCaseInsensitive}},
			},
		}},
	}

	result, err := mongodb.Paginate[*orderreadmodels.OrderReadModel](ctx, listQuery, collection, filter)
	if err != nil {
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				"[mongoOrderReadRepository_SearchOrders.Paginate] error in the paginate",
			),
		)
	}

	span.SetAttributes(attribute.Object("OrdersResult", result))

	m.log.Infow(
		fmt.Sprintf(
			"[mongoOrderReadRepository.SearchOrders] orders loaded for search term '%s'",
			searchText,
		),
		logger.Fields{ordersResultLogKey: result},
	)

	return result, nil
}

func (m mongoOrderReadRepository) GetOrderByID(
	ctx context.Context,
	id uuid.UUID,
) (*orderreadmodels.OrderReadModel, error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.GetOrderById")

	span.SetAttributes(attribute2.String(spanAttrID, id.String()))
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	var order orderreadmodels.OrderReadModel
	if err := collection.FindOne(ctx, bson.M{mongoIDField: id.String()}).Decode(&order); err != nil {
		// ErrNoDocuments means that the filter did not match any documents in the collection
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}

		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"[mongoOrderReadRepository_GetOrderById.FindOne] can't find the order with id %s into the database.",
					id,
				),
			),
		)
	}

	span.SetAttributes(attribute.Object(orderFieldKey, order))

	m.log.Infow(
		fmt.Sprintf("[mongoOrderReadRepository.GetOrderById] order with id %s laoded", id.String()),
		logger.Fields{orderFieldKey: order, logKeyID: id},
	)

	return &order, nil
}

func (m mongoOrderReadRepository) GetOrderByOrderID(
	ctx context.Context,
	orderID uuid.UUID,
) (*orderreadmodels.OrderReadModel, error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.GetOrderByOrderId")

	span.SetAttributes(attribute2.String(spanAttrOrderID, orderID.String()))
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	var order orderreadmodels.OrderReadModel
	if err := collection.FindOne(ctx, bson.M{mongoOrderIDField: orderID.String()}).Decode(&order); err != nil {
		// ErrNoDocuments means that the filter did not match any documents in the collection
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}

		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"[mongoOrderReadRepository_GetOrderById.FindOne] can't find the order with orderId %s into the database.",
					orderID.String(),
				),
			),
		)
	}

	span.SetAttributes(attribute.Object(orderFieldKey, order))

	m.log.Infow(
		fmt.Sprintf(
			"[mongoOrderReadRepository.GetOrderById] order with orderId %s laoded",
			orderID.String(),
		),
		logger.Fields{orderFieldKey: order, mongoOrderIDField: orderID},
	)

	return &order, nil
}

func (m mongoOrderReadRepository) CreateOrder(
	ctx context.Context,
	order *orderreadmodels.OrderReadModel,
) (*orderreadmodels.OrderReadModel, error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.CreateOrder")
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	_, err := collection.InsertOne(ctx, order, &options.InsertOneOptions{})
	if err != nil {
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				"[mongoOrderReadRepository_CreateOrder.InsertOne] error in the inserting order into the database.",
			),
		)
	}

	span.SetAttributes(attribute.Object(orderFieldKey, order))

	m.log.Infow(
		fmt.Sprintf(
			"[mongoOrderReadRepository.CreateOrder] order with id '%s' created",
			order.OrderID,
		),
		logger.Fields{orderFieldKey: order, logKeyID: order.OrderID},
	)

	return order, nil
}

func (m mongoOrderReadRepository) UpdateOrder(
	ctx context.Context,
	order *orderreadmodels.OrderReadModel,
) (*orderreadmodels.OrderReadModel, error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.UpdateOrder")
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	ops := options.FindOneAndUpdate()
	ops.SetReturnDocument(options.After)
	ops.SetUpsert(true)

	var updated orderreadmodels.OrderReadModel
	if err := collection.FindOneAndUpdate(ctx, bson.M{mongoIDField: order.OrderID}, bson.M{"$set": order}, ops).Decode(&updated); err != nil {
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"[mongoOrderReadRepository_UpdateOrder.FindOneAndUpdate] error in updating order with id %s into the database.",
					order.OrderID,
				),
			),
		)
	}

	span.SetAttributes(attribute.Object(orderFieldKey, order))

	m.log.Infow(
		fmt.Sprintf(
			"[mongoOrderReadRepository.UpdateOrder] order with id '%s' updated",
			order.OrderID,
		),
		logger.Fields{orderFieldKey: order, logKeyID: order.OrderID},
	)

	return &updated, nil
}

func (m mongoOrderReadRepository) DeleteOrderByID(ctx context.Context, id uuid.UUID) error {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.DeleteOrderByID")

	span.SetAttributes(attribute2.String(spanAttrID, id.String()))
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	if err := collection.FindOneAndDelete(ctx, bson.M{mongoIDField: id.String()}).Err(); err != nil {
		return utils2.TraceStatusFromContext(ctx, errors.WrapIf(err, fmt.Sprintf(
			"[mongoOrderReadRepository_DeleteOrderByID.FindOneAndDelete] error in deleting order with id %d from the database.",
			id,
		)))
	}

	m.log.Infow(
		fmt.Sprintf("[mongoOrderReadRepository.DeleteOrderByID] order with id %s deleted", id),
		logger.Fields{logKeyID: id},
	)

	return nil
}
