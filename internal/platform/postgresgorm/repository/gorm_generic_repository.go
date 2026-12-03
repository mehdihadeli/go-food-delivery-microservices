package repository

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"emperror.dev/errors"
	"github.com/iancoleman/strcase"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/data"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/data/specification"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	gormPostgres "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/helpers/gormextensions"
	reflectionHelper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/reflectionhelper"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

// gorm generic repository.
type gormGenericRepository[TDataModel interface{}, TEntity interface{}] struct {
	db     *gorm.DB
	mapper *mapper.Mapper
}

// NewGenericGormRepositoryWithDataModel create new gorm generic repository.
func NewGenericGormRepositoryWithDataModel[TDataModel, TEntity interface{}](
	db *gorm.DB,
	m *mapper.Mapper,
) data.GenericRepositoryWithDataModel[TDataModel, TEntity] {
	return &gormGenericRepository[TDataModel, TEntity]{
		db:     db,
		mapper: m,
	}
}

// NewGenericGormRepository create new gorm generic repository.
func NewGenericGormRepository[TEntity interface{}](
	db *gorm.DB,
	m *mapper.Mapper,
) data.GenericRepository[TEntity] {
	return &gormGenericRepository[TEntity, TEntity]{
		db:     db,
		mapper: m,
	}
}

func (r *gormGenericRepository[TDataModel, TEntity]) Add(
	ctx context.Context,
	entity TEntity,
) error {
	dataModelType := typeMapper.GetGenericTypeByT[TDataModel]()
	modelType := typeMapper.GetGenericTypeByT[TEntity]()

	if modelType == dataModelType {
		return r.db.WithContext(ctx).Create(entity).Error
	}

	return r.persistWithDataModel(ctx, entity, (*gorm.DB).Create)
}

func (r *gormGenericRepository[TDataModel, TEntity]) persistWithDataModel(
	ctx context.Context,
	entity TEntity,
	persist func(tx *gorm.DB, value interface{}) *gorm.DB,
) error {
	dataModel, err := mapper.Map[TDataModel](r.mapper, entity)
	if err != nil {
		return err
	}

	err = persist(r.db.WithContext(ctx), dataModel).Error
	if err != nil {
		return err
	}

	e, err := mapper.Map[TEntity](r.mapper, dataModel)
	if err != nil {
		return err
	}

	reflectionHelper.SetValue[TEntity](entity, e)

	return nil
}

func (r *gormGenericRepository[TDataModel, TEntity]) AddAll(
	ctx context.Context,
	entities []TEntity,
) error {
	for _, entity := range entities {
		err := r.Add(ctx, entity)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *gormGenericRepository[TDataModel, TEntity]) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (TEntity, error) {
	dataModelType := typeMapper.GetGenericTypeByT[TDataModel]()
	modelType := typeMapper.GetGenericTypeByT[TEntity]()

	var zero TEntity

	if modelType == dataModelType {
		var model TEntity
		if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
			return zero, findByIDError(err, id)
		}

		return model, nil
	}

	var dataModel TDataModel
	if err := r.db.WithContext(ctx).First(&dataModel, id).Error; err != nil {
		return zero, findByIDError(err, id)
	}

	entity, err := mapper.Map[TEntity](r.mapper, dataModel)
	if err != nil {
		return zero, err
	}

	return entity, nil
}

func findByIDError(err error, id uuid.UUID) error {
	message := fmt.Sprintf("can't find the entity with id %s into the database.", id.String())
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return customErrors.NewNotFoundErrorWrap(err, message)
	}

	return errors.WrapIf(err, message)
}

func (r *gormGenericRepository[TDataModel, TEntity]) GetAll(
	ctx context.Context,
	listQuery *utils.ListQuery,
) (*utils.ListResult[TEntity], error) {
	result, err := gormPostgres.Paginate[TDataModel, TEntity](
		ctx,
		r.mapper,
		listQuery,
		r.db,
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *gormGenericRepository[TDataModel, TEntity]) Search(
	ctx context.Context,
	searchTerm string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[TEntity], error) {
	fields := reflectionHelper.GetAllFields(
		typeMapper.GetGenericTypeByT[TDataModel](),
	)
	query := r.db

	for _, field := range fields {
		if field.Type.Kind() != reflect.String {
			continue
		}

		query = query.Or(
			fmt.Sprintf("%s LIKE ?", strcase.ToSnake(field.Name)),
			"%"+strings.ToLower(searchTerm)+"%",
		)
	}

	result, err := gormPostgres.Paginate[TDataModel, TEntity](
		ctx,
		r.mapper,
		listQuery,
		query,
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *gormGenericRepository[TDataModel, TEntity]) GetByFilter(
	ctx context.Context,
	filters map[string]interface{},
) ([]TEntity, error) {
	dataModelType := typeMapper.GetGenericTypeByT[TDataModel]()

	modelType := typeMapper.GetGenericTypeByT[TEntity]()
	if modelType == dataModelType {
		var models []TEntity

		err := r.db.WithContext(ctx).Where(filters).Find(&models).Error
		if err != nil {
			return nil, err
		}

		return models, nil
	}

	var dataModels []TDataModel

	err := r.db.WithContext(ctx).Where(filters).Find(&dataModels).Error
	if err != nil {
		return nil, err
	}

	return mapDataModels[TDataModel, TEntity](r.mapper, dataModels)
}

func mapDataModels[TDataModel, TEntity interface{}](m *mapper.Mapper, dataModels []TDataModel) ([]TEntity, error) {
	models, err := mapper.Map[[]TEntity](m, dataModels)
	if err != nil {
		return nil, err
	}

	return models, nil
}

func (r *gormGenericRepository[TDataModel, TEntity]) GetByFuncFilter(
	_ context.Context,
	_ func(TEntity) bool,
) ([]TEntity, error) {
	return nil, nil
}

func (r *gormGenericRepository[TDataModel, TEntity]) FirstOrDefault(
	_ context.Context,
	_ map[string]interface{},
) (TEntity, error) {
	var zero TEntity

	return zero, nil
}

func (r *gormGenericRepository[TDataModel, TEntity]) Update(
	ctx context.Context,
	entity TEntity,
) error {
	dataModelType := typeMapper.GetGenericTypeByT[TDataModel]()

	modelType := typeMapper.GetGenericTypeByT[TEntity]()
	if modelType == dataModelType {
		return r.db.WithContext(ctx).Save(entity).Error
	}

	return r.persistWithDataModel(ctx, entity, (*gorm.DB).Save)
}

func (r *gormGenericRepository[TDataModel, TEntity]) UpdateAll(
	ctx context.Context,
	entities []TEntity,
) error {
	for _, e := range entities {
		err := r.Update(ctx, e)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *gormGenericRepository[TDataModel, TEntity]) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	// Checked through GetByID so a missing row is reported as not found and so a
	// repository with a separate data model sees only live rows.
	if _, err := r.GetByID(ctx, id); err != nil {
		return err
	}

	dataModelType := typeMapper.GetGenericTypeByT[TDataModel]()
	modelType := typeMapper.GetGenericTypeByT[TEntity]()

	var value interface{}
	if modelType == dataModelType {
		value = typeMapper.GenericInstanceByT[TEntity]()
	} else {
		// Delete the data model: it is the type that declares gorm.DeletedAt, so
		// deleting the entity would silently turn a soft delete into a hard one.
		value = typeMapper.GenericInstanceByT[TDataModel]()
	}

	if err := r.db.WithContext(ctx).Delete(value, id).Error; err != nil {
		return err
	}

	return nil
}

func (r *gormGenericRepository[TDataModel, TEntity]) SkipTake(
	ctx context.Context,
	skip int,
	take int,
) ([]TEntity, error) {
	dataModelType := typeMapper.GetGenericTypeByT[TDataModel]()

	modelType := typeMapper.GetGenericTypeByT[TEntity]()
	if modelType == dataModelType {
		var models []TEntity

		err := r.db.WithContext(ctx).
			Offset(skip).
			Limit(take).
			Find(&models).
			Error
		if err != nil {
			return nil, err
		}

		return models, nil
	}

	var dataModels []TDataModel

	err := r.db.WithContext(ctx).Offset(skip).Limit(take).Find(&dataModels).Error
	if err != nil {
		return nil, err
	}

	return mapDataModels[TDataModel, TEntity](r.mapper, dataModels)
}

func (r *gormGenericRepository[TDataModel, TEntity]) Count(
	ctx context.Context,
) int64 {
	var (
		dataModel TDataModel
		count     int64
	)

	r.db.WithContext(ctx).Model(&dataModel).Count(&count)

	return count
}

func (r *gormGenericRepository[TDataModel, TEntity]) Find(
	ctx context.Context,
	spec specification.Specification,
) ([]TEntity, error) {
	dataModelType := typeMapper.GetGenericTypeByT[TDataModel]()

	modelType := typeMapper.GetGenericTypeByT[TEntity]()
	if modelType == dataModelType {
		var models []TEntity

		err := r.db.WithContext(ctx).
			Where(spec.GetQuery(), spec.GetValues()...).
			Find(&models).
			Error
		if err != nil {
			return nil, err
		}

		return models, nil
	}

	var dataModels []TDataModel

	err := r.db.WithContext(ctx).Where(spec.GetQuery(), spec.GetValues()...).Find(&dataModels).Error
	if err != nil {
		return nil, err
	}

	return mapDataModels[TDataModel, TEntity](r.mapper, dataModels)
}
