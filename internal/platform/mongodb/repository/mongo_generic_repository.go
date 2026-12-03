package repository

import (
	"context"
	"fmt"

	"emperror.dev/errors"
	"github.com/goccy/go-reflect"
	"github.com/iancoleman/strcase"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/data"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/data/specification"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	reflectionHelper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/reflectionhelper"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	uuid "github.com/satori/go.uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	mongoIDKey       = "_id"
	mongoOrOperator  = "$or"
	mongoSetOperator = "$set"
	idFieldName      = "Id"
	idFieldNameAlt   = "ID"
)

var errIDFieldNotFound = errors.New("id field not found")

// https://github.com/Kamva/mgm
// https://github.com/mongodb/mongo-go-driver
// https://blog.logrocket.com/how-to-use-mongodb-with-go/
// https://www.mongodb.com/docs/drivers/go/current/quick-reference/
// https://www.mongodb.com/docs/drivers/go/current/fundamentals/bson/
// https://www.mongodb.com/docs
type mongoGenericRepository[TDataModel interface{}, TEntity interface{}] struct {
	db             *mongo.Client
	databaseName   string
	collectionName string
	mapper         *mapper.Mapper
}

// NewGenericMongoRepositoryWithDataModel create new gorm generic repository.
func NewGenericMongoRepositoryWithDataModel[TDataModel, TEntity interface{}](
	db *mongo.Client,
	databaseName string,
	collectionName string,
	m *mapper.Mapper,
) data.GenericRepositoryWithDataModel[TDataModel, TEntity] {
	return &mongoGenericRepository[TDataModel, TEntity]{
		db:             db,
		collectionName: collectionName,
		databaseName:   databaseName,
		mapper:         m,
	}
}

// NewGenericMongoRepository create new gorm generic repository.
func NewGenericMongoRepository[TEntity interface{}](
	db *mongo.Client,
	databaseName string,
	collectionName string,
	m *mapper.Mapper,
) data.GenericRepository[TEntity] {
	return &mongoGenericRepository[TEntity, TEntity]{
		db:             db,
		collectionName: collectionName,
		databaseName:   databaseName,
		mapper:         m,
	}
}

func (m *mongoGenericRepository[TDataModel, TEntity]) Add(
	ctx context.Context,
	entity TEntity,
) error {
	if isSameModelType[TDataModel, TEntity]() {
		_, err := m.collection().InsertOne(ctx, entity, &options.InsertOneOptions{})

		return err
	}

	dataModel, err := mapper.Map[TDataModel](m.mapper, entity)
	if err != nil {
		return err
	}

	_, err = m.collection().InsertOne(ctx, dataModel, &options.InsertOneOptions{})
	if err != nil {
		return err
	}

	e, err := mapper.Map[TEntity](m.mapper, dataModel)
	if err != nil {
		return err
	}

	reflectionHelper.SetValue[TEntity](entity, e)

	return nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) AddAll(
	ctx context.Context,
	entities []TEntity,
) error {
	for _, entity := range entities {
		err := m.Add(ctx, entity)
		if err != nil {
			return err
		}
	}

	return nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (TEntity, error) {
	if isSameModelType[TDataModel, TEntity]() {
		var model TEntity
		// https://www.mongodb.com/docs/drivers/go/current/fundamentals/crud/read-operations/query-document/
		// https://www.mongodb.com/docs/drivers/go/current/quick-reference/
		// https://www.mongodb.com/docs/drivers/go/current/fundamentals/bson/
		// https://pkg.go.dev/go.mongodb.org/mongo-driver@v1.10.3/bson
		if err := m.collection().FindOne(ctx, bson.M{mongoIDKey: id.String()}).Decode(&model); err != nil {
			return *new(TEntity), findByIDError(err, id)
		}

		return model, nil
	}

	var dataModel TDataModel
	if err := m.collection().FindOne(ctx, bson.M{mongoIDKey: id.String()}).Decode(&dataModel); err != nil {
		return *new(TEntity), findByIDError(err, id)
	}

	entity, err := mapper.Map[TEntity](m.mapper, dataModel)
	if err != nil {
		return *new(TEntity), err
	}

	return entity, nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) GetAll(
	ctx context.Context,
	listQuery *utils.ListQuery,
) (*utils.ListResult[TEntity], error) {
	collection := m.collection()

	if isSameModelType[TDataModel, TEntity]() {
		result, err := mongodb.Paginate[TEntity](ctx, listQuery, collection, nil)
		if err != nil {
			return nil, err
		}

		return result, nil
	}

	result, err := mongodb.Paginate[TDataModel](ctx, listQuery, collection, nil)
	if err != nil {
		return nil, err
	}

	models, err := utils.ListResultToListResultDto[TEntity](m.mapper, result)
	if err != nil {
		return nil, err
	}

	return models, nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) Search(
	ctx context.Context,
	searchTerm string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[TEntity], error) {
	collection := m.collection()

	if isSameModelType[TDataModel, TEntity]() {
		result, err := mongodb.Paginate[TEntity](ctx, listQuery, collection, buildSearchFilter[TEntity](searchTerm))
		if err != nil {
			return nil, err
		}

		return result, nil
	}

	result, err := mongodb.Paginate[TDataModel](ctx, listQuery, collection, buildSearchFilter[TDataModel](searchTerm))
	if err != nil {
		return nil, err
	}

	models, err := utils.ListResultToListResultDto[TEntity](m.mapper, result)
	if err != nil {
		return nil, err
	}

	return models, nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) GetByFilter(
	ctx context.Context,
	filters map[string]interface{},
) ([]TEntity, error) {
	collection := m.collection()

	// we could use also bson.D{} for filtering, it is also a map
	cursorResult, err := collection.Find(ctx, filters)
	if err != nil {
		return nil, err
	}

	defer cursorResult.Close(ctx)

	return decodeCursor[TDataModel, TEntity](ctx, m.mapper, cursorResult)
}

func (m *mongoGenericRepository[TDataModel, TEntity]) GetByFuncFilter(
	_ context.Context,
	_ func(TEntity) bool,
) ([]TEntity, error) {
	return nil, nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) FirstOrDefault(
	ctx context.Context,
	filters map[string]interface{},
) (TEntity, error) {
	if isSameModelType[TDataModel, TEntity]() {
		var model TEntity
		// we could use also bson.D{} for filtering, it is also a map
		if err := m.collection().FindOne(ctx, filters).Decode(&model); err != nil {
			return *new(TEntity), ignoreNoDocuments(err)
		}

		return model, nil
	}

	var dataModel TDataModel
	if err := m.collection().FindOne(ctx, filters).Decode(&dataModel); err != nil {
		return *new(TEntity), ignoreNoDocuments(err)
	}

	model, err := mapper.Map[TEntity](m.mapper, dataModel)
	if err != nil {
		return *new(TEntity), err
	}

	return model, nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) Update(
	ctx context.Context,
	entity TEntity,
) error {
	collection := m.collection()
	ops := options.FindOneAndUpdate()
	ops.SetReturnDocument(options.After)
	ops.SetUpsert(true)

	if isSameModelType[TDataModel, TEntity]() {
		id, err := idFieldValue(entity)
		if err != nil {
			return err
		}

		var updated TEntity
		// https://www.mongodb.com/docs/manual/reference/method/db.collection.findOneAndUpdate/
		if err := collection.FindOneAndUpdate(ctx, bson.M{mongoIDKey: id}, bson.M{mongoSetOperator: entity}, ops).Decode(&updated); err != nil {
			return err
		}

		return nil
	}

	dataModel, err := mapper.Map[TDataModel](m.mapper, entity)
	if err != nil {
		return err
	}

	id, err := idFieldValue(dataModel)
	if err != nil {
		return err
	}

	// https://www.mongodb.com/docs/manual/reference/method/db.collection.findOneAndUpdate/
	if err := collection.FindOneAndUpdate(ctx, bson.M{mongoIDKey: id}, bson.M{mongoSetOperator: dataModel}, ops).Decode(&dataModel); err != nil {
		return err
	}

	e, err := mapper.Map[TEntity](m.mapper, dataModel)
	if err != nil {
		return err
	}

	reflectionHelper.SetValue[TEntity](entity, e)

	return nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) UpdateAll(
	ctx context.Context,
	entities []TEntity,
) error {
	for _, e := range entities {
		err := m.Update(ctx, e)
		if err != nil {
			return err
		}
	}

	return nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	if err := m.collection().FindOneAndDelete(ctx, bson.M{mongoIDKey: id.String()}).Err(); err != nil {
		return err
	}

	return nil
}

func (m *mongoGenericRepository[TDataModel, TEntity]) SkipTake(
	ctx context.Context,
	skip int,
	take int,
) ([]TEntity, error) {
	l := int64(take)
	s := int64(skip)

	cursorResult, err := m.collection().Find(ctx, bson.D{}, &options.FindOptions{
		Limit: &l,
		Skip:  &s,
	})
	if err != nil {
		return nil, err
	}

	defer cursorResult.Close(ctx)

	return decodeCursor[TDataModel, TEntity](ctx, m.mapper, cursorResult)
}

func (m *mongoGenericRepository[TDataModel, TEntity]) Count(
	ctx context.Context,
) int64 {
	count, err := m.collection().CountDocuments(ctx, bson.M{})
	if err != nil {
		return 0
	}

	return count
}

func (m *mongoGenericRepository[TDataModel, TEntity]) Find(
	_ context.Context,
	_ specification.Specification,
) ([]TEntity, error) {
	panic("implement me")
}

func (m *mongoGenericRepository[TDataModel, TEntity]) collection() *mongo.Collection {
	return m.db.Database(m.databaseName).Collection(m.collectionName)
}

func isSameModelType[TDataModel, TEntity interface{}]() bool {
	return typeMapper.GetGenericTypeByT[TDataModel]() == typeMapper.GetGenericTypeByT[TEntity]()
}

// decodeCursor maps the documents to TEntity, going through TDataModel when the two types differ.
func decodeCursor[TDataModel, TEntity interface{}](
	ctx context.Context,
	m *mapper.Mapper,
	cursor *mongo.Cursor,
) ([]TEntity, error) {
	if isSameModelType[TDataModel, TEntity]() {
		return decodeAll[TEntity](ctx, cursor)
	}

	dataModels, err := decodeAll[TDataModel](ctx, cursor)
	if err != nil {
		return nil, err
	}

	models, err := mapper.Map[[]TEntity](m, dataModels)
	if err != nil {
		return nil, err
	}

	return models, nil
}

func decodeAll[T interface{}](ctx context.Context, cursor *mongo.Cursor) ([]T, error) {
	var items []T

	for cursor.Next(ctx) {
		var item T
		if err := cursor.Decode(&item); err != nil {
			return nil, errors.WrapIf(err, "Find")
		}

		items = append(items, item)
	}

	return items, nil
}

func buildSearchFilter[T interface{}](searchTerm string) bson.D {
	var values bson.A

	for _, field := range reflectionHelper.GetAllFields(typeMapper.GetGenericTypeByT[T]()) {
		if field.Type.Kind() != reflect.String {
			continue
		}

		name := strcase.ToLowerCamel(field.Name)
		values = append(values, bson.D{{Key: name, Value: primitive.Regex{Pattern: searchTerm}}})
	}

	return bson.D{{Key: mongoOrOperator, Value: values}}
}

func idFieldValue[T interface{}](object T) (interface{}, error) {
	id := reflectionHelper.GetFieldValueByName(object, idFieldName)
	if id == nil {
		id = reflectionHelper.GetFieldValueByName(object, idFieldNameAlt)
	}

	if id == nil {
		return nil, errIDFieldNotFound
	}

	return id, nil
}

// findByIDError wraps the lookup error; a missing document becomes a NotFound error.
func findByIDError(err error, id uuid.UUID) error {
	msg := fmt.Sprintf("can't find the entity with id %s into the database.", id.String())

	if errors.Is(err, mongo.ErrNoDocuments) {
		return customErrors.NewNotFoundErrorWrap(err, msg)
	}

	return errors.WrapIf(err, msg)
}

// ignoreNoDocuments treats a filter that matches no document as a non-error, returning any other error unchanged.
func ignoreNoDocuments(err error) error {
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil
	}

	return err
}
