package gormextensions

import (
	"context"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/constants"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/scopes"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	"gorm.io/gorm"
)

func GetTxFromContext(ctx context.Context) (*gorm.DB, error) {
	gCtx, gCtxOk := ctx.(*contracts.GormContext)
	if gCtxOk {
		return gCtx.Tx, nil
	}

	tx, ok := ctx.Value(constants.TxKey).(*gorm.DB)
	if !ok {
		return nil, errors.New("Transaction not found in context")
	}

	return tx, nil
}

func GetTxFromContextIfExists(ctx context.Context) *gorm.DB {
	gCtx, gCtxOk := ctx.(*contracts.GormContext)
	if gCtxOk {
		return gCtx.Tx
	}

	tx, ok := ctx.Value(constants.TxKey).(*gorm.DB)
	if !ok {
		return nil
	}

	return tx
}

func SetTxToContext(ctx context.Context, tx *gorm.DB) *contracts.GormContext {
	newCtx := context.WithValue(ctx, constants.TxKey, tx)
	gormContext := &contracts.GormContext{Tx: tx, Context: newCtx}

	return gormContext
}

// Ref: https://dev.to/rafaelgfirmino/pagination-using-gorm-scopes-3k5f

func Paginate[TDataModel, TEntity any](
	ctx context.Context,
	m *mapper.Mapper,
	listQuery *utils.ListQuery,
	db *gorm.DB,
) (*utils.ListResult[TEntity], error) {
	var (
		items     []TEntity
		totalRows int64
	)

	// A repository whose data model and entity differ must query the data model:
	// only it carries the table definition, soft delete column and database tags.
	// Querying the entity directly would bypass all of them.
	if typeMapper.GetGenericTypeByT[TDataModel]() == typeMapper.GetGenericTypeByT[TEntity]() {
		// https://gorm.io/docs/advanced_query.html#Smart-Select-Fields
		if err := db.Scopes(scopes.FilterPaginate[TDataModel](ctx, listQuery)).Find(&items).Error; err != nil {
			return nil, errors.WrapIf(err, "error in finding products.")
		}

		return utils.NewListResult[TEntity](items, listQuery.GetSize(), listQuery.GetPage(), totalRows), nil
	}

	var dataModels []TDataModel
	if err := db.Scopes(scopes.FilterPaginate[TDataModel](ctx, listQuery)).Find(&dataModels).Error; err != nil {
		return nil, errors.WrapIf(err, "error in finding products.")
	}

	mapped, err := mapper.Map[[]TEntity](m, dataModels)
	if err != nil {
		return nil, errors.WrapIf(err, "error in mapping data models to entities.")
	}

	items = mapped

	return utils.NewListResult[TEntity](
		items,
		listQuery.GetSize(),
		listQuery.GetPage(),
		totalRows,
	), nil
}
