package gormdbcontext

import (
	"context"
	"fmt"

	"github.com/iancoleman/strcase"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	defaultlogger "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/defaultlogger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/scopes"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

func Exists[TDataModel interface{}](
	ctx context.Context,
	dbContext contracts.GormDBContext,
	id uuid.UUID,
) bool {
	var count int64

	dataModel := typeMapper.GenericInstanceByT[TDataModel]()

	dbContext.DB().WithContext(ctx).Model(dataModel).Scopes(scopes.FilterByID(id)).Count(&count)

	return count > 0
}

func FindModelByID[TDataModel, TModel interface{}](
	ctx context.Context,
	m *mapper.Mapper,
	dbContext contracts.GormDBContext,
	id uuid.UUID,
) (TModel, error) {
	var dataModel TDataModel

	// https://gorm.io/docs/query.html#Retrieving-objects-with-primary-key
	// https://gorm.io/docs/query.html#Struct-amp-Map-Conditions
	// https://gorm.io/docs/query.html#Inline-Condition
	// https://gorm.io/docs/advanced_query.html
	// result := c.WithContext(ctx).First(&dataModel, "id = ?", id)
	// result := c.WithContext(ctx).First(&TDataModel{Id: id})
	// result := c.WithContext(ctx).Scopes(scopes.FilterByID(id)).First(&dataModel)

	modelName := strcase.ToSnake(typeMapper.GetGenericNonePointerTypeNameByT[TModel]())
	dataModelName := strcase.ToSnake(typeMapper.GetGenericNonePointerTypeNameByT[TDataModel]())

	result := dbContext.DB().WithContext(ctx).First(&dataModel, id)
	if result.Error != nil {
		return *new(TModel), customErrors.NewNotFoundErrorWrap(
			result.Error,
			fmt.Sprintf(
				"%s with id %#q not found in the database",
				dataModelName,
				id.String(),
			),
		)
	}

	defaultlogger.GetLogger().Infof("Number of affected rows are: %d", result.RowsAffected)

	resultModel, err := mapper.Map[TModel](m, dataModel)
	if err != nil {
		return *new(TModel), customErrors.NewInternalServerErrorWrap(
			err,
			fmt.Sprintf("error in the mapping %s", modelName),
		)
	}

	return resultModel, nil
}

func FindDataModelByID[TDataModel interface{}](
	ctx context.Context,
	dbContext contracts.GormDBContext,
	id uuid.UUID,
) (TDataModel, error) {
	var dataModel TDataModel

	// https://gorm.io/docs/query.html#Retrieving-objects-with-primary-key
	// https://gorm.io/docs/query.html#Struct-amp-Map-Conditions
	// https://gorm.io/docs/query.html#Inline-Condition
	// https://gorm.io/docs/advanced_query.html
	// result := c.WithContext(ctx).First(&dataModel, "id = ?", id)
	// result := c.WithContext(ctx).First(&TDataModel{Id: id})
	// result := c.WithContext(ctx).Scopes(scopes.FilterByID(id)).First(&dataModel)

	dataModelName := strcase.ToSnake(typeMapper.GetGenericNonePointerTypeNameByT[TDataModel]())

	result := dbContext.DB().WithContext(ctx).First(&dataModel, id)
	if result.Error != nil {
		return *new(TDataModel), customErrors.NewNotFoundErrorWrap(
			result.Error,
			fmt.Sprintf(
				"%s with id %#q not found in the database",
				dataModelName,
				id.String(),
			),
		)
	}

	defaultlogger.GetLogger().Infof("Number of affected rows are: %d", result.RowsAffected)

	return dataModel, nil
}

// DeleteDataModelByID delete the data-model inner a tx if exists.
func DeleteDataModelByID[TDataModel interface{}](
	ctx context.Context,
	dbContext contracts.GormDBContext,
	id uuid.UUID,
) error {
	txDBContext := dbContext.WithTxIfExists(ctx)

	dataModelName := strcase.ToSnake(typeMapper.GetGenericNonePointerTypeNameByT[TDataModel]())

	exists := Exists[TDataModel](ctx, dbContext, id)
	if !exists {
		return customErrors.NewNotFoundError(fmt.Sprintf("%s with id %#q not found in the database",
			dataModelName,
			id.String(),
		))
	}

	dataModel := typeMapper.GenericInstanceByT[TDataModel]()

	// https://gorm.io/docs/delete.html#Delete-a-Record
	// https://gorm.io/docs/delete.html#Find-soft-deleted-records
	// result := dbContext.WithContext(ctx).Delete(&TDataModel{Id: id})
	result := txDBContext.DB().WithContext(ctx).Delete(dataModel, id)
	if result.Error != nil {
		return customErrors.NewInternalServerErrorWrap(
			result.Error,
			fmt.Sprintf(
				"error in deleting %s with id %#q in the database",
				dataModelName,
				id.String(),
			),
		)
	}

	defaultlogger.GetLogger().Infof("Number of affected rows are: %d", result.RowsAffected)

	return nil
}

// persistModel maps model to TDataModel, runs persist inside a tx if exists and maps the persisted data back to TModel.
func persistModel[TDataModel, TModel interface{}](
	ctx context.Context,
	m *mapper.Mapper,
	dbContext contracts.GormDBContext,
	model TModel,
	persist func(db *gorm.DB, dataModel TDataModel) *gorm.DB,
	persistErr func(err error, modelName string) error,
) (TModel, error) {
	txDBContext := dbContext.WithTxIfExists(ctx)

	dataModelName := strcase.ToSnake(typeMapper.GetGenericNonePointerTypeNameByT[TDataModel]())
	modelName := strcase.ToSnake(typeMapper.GetGenericNonePointerTypeNameByT[TModel]())

	dataModel, err := mapper.Map[TDataModel](m, model)
	if err != nil {
		return *new(TModel), customErrors.NewInternalServerErrorWrap(
			err,
			fmt.Sprintf("error in the mapping %s", dataModelName),
		)
	}

	result := persist(txDBContext.DB().WithContext(ctx), dataModel)
	if result.Error != nil {
		return *new(TModel), persistErr(result.Error, modelName)
	}

	defaultlogger.GetLogger().Infof("Number of affected rows are: %d", result.RowsAffected)

	resultModel, err := mapper.Map[TModel](m, dataModel)
	if err != nil {
		return *new(TModel), customErrors.NewInternalServerErrorWrap(
			err,
			fmt.Sprintf("error in the mapping %s", modelName),
		)
	}

	return resultModel, err
}

// AddModel add the model inner a tx if exists.
func AddModel[TDataModel, TModel interface{}](
	ctx context.Context,
	m *mapper.Mapper,
	dbContext contracts.GormDBContext,
	model TModel,
) (TModel, error) {
	return persistModel(
		ctx,
		m,
		dbContext,
		model,
		// https://gorm.io/docs/create.html
		func(db *gorm.DB, dataModel TDataModel) *gorm.DB {
			return db.Create(dataModel)
		},
		func(err error, modelName string) error {
			return customErrors.NewConflictErrorWrap(err, fmt.Sprintf("%s already exists", modelName))
		},
	)
}

// AddDataModel add the data-model inner a tx if exists.
func AddDataModel[TDataModel interface{}](
	ctx context.Context,
	dbContext contracts.GormDBContext,
	dataModel TDataModel,
) (TDataModel, error) {
	txDBContext := dbContext.WithTxIfExists(ctx)

	dataModelName := strcase.ToSnake(typeMapper.GetGenericNonePointerTypeNameByT[TDataModel]())

	// https://gorm.io/docs/create.html
	result := txDBContext.DB().WithContext(ctx).Create(dataModel)
	if result.Error != nil {
		return *new(TDataModel), customErrors.NewConflictErrorWrap(
			result.Error,
			fmt.Sprintf("%s already exists", dataModelName),
		)
	}

	defaultlogger.GetLogger().Infof("Number of affected rows are: %d", result.RowsAffected)

	return dataModel, nil
}

// UpdateModel update the model inner a tx if exists.
func UpdateModel[TDataModel, TModel interface{}](
	ctx context.Context,
	m *mapper.Mapper,
	dbContext contracts.GormDBContext,
	model TModel,
) (TModel, error) {
	return persistModel(
		ctx,
		m,
		dbContext,
		model,
		// https://gorm.io/docs/update.html
		func(db *gorm.DB, dataModel TDataModel) *gorm.DB {
			return db.Updates(dataModel)
		},
		func(err error, modelName string) error {
			return customErrors.NewInternalServerErrorWrap(err, fmt.Sprintf("error in updating the %s", modelName))
		},
	)
}

// UpdateDataModel update the data-model inner a tx if exists.
func UpdateDataModel[TDataModel interface{}](
	ctx context.Context,
	dbContext contracts.GormDBContext,
	dataModel TDataModel,
) (TDataModel, error) {
	txDBContext := dbContext.WithTxIfExists(ctx)

	dataModelName := strcase.ToSnake(typeMapper.GetGenericNonePointerTypeNameByT[TDataModel]())

	// https://gorm.io/docs/update.html
	result := txDBContext.DB().WithContext(ctx).Updates(dataModel)
	if result.Error != nil {
		return *new(TDataModel), customErrors.NewInternalServerErrorWrap(
			result.Error,
			fmt.Sprintf("error in updating the %s", dataModelName),
		)
	}

	defaultlogger.GetLogger().Infof("Number of affected rows are: %d", result.RowsAffected)

	return dataModel, nil
}
