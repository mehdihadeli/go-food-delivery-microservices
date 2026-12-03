package creatingproductv1

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/contracts/productsv1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/cqrs"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/gormdbcontext"
	datamodel "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/data/datamodels"
	productfxparams "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/fxparams"
	productmodels "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/models"
	"github.com/mehdihadeli/go-mediatr"
)

const messageIDLogField = "MessageId"

type createProductHandler struct {
	productfxparams.ProductHandlerParams
}

func NewCreateProductHandler(
	params productfxparams.ProductHandlerParams,
) cqrs.RequestHandlerWithRegisterer[*CreateProduct, *CreateProductResponseDto] {
	return &createProductHandler{
		ProductHandlerParams: params,
	}
}

func (c *createProductHandler) RegisterHandler() error {
	return mediatr.RegisterRequestHandler[*CreateProduct, *CreateProductResponseDto](
		c,
	)
}

func (c *createProductHandler) Handle(
	ctx context.Context,
	command *CreateProduct,
) (*CreateProductResponseDto, error) {
	product := &productmodels.Product{
		ID:          command.ProductID,
		Name:        command.Name,
		Description: command.Description,
		Price:       command.Price,
		CreatedAt:   command.CreatedAt,
	}

	var createProductResult *CreateProductResponseDto

	result, err := gormdbcontext.AddModel[*datamodel.ProductDataModel, *productmodels.Product](
		ctx,
		c.Mapper,
		c.CatalogsDBContext,
		product,
	)
	if err != nil {
		return nil, err
	}

	productCreated := productsv1.NewProductCreatedV1(
		result.ID.String(),
		result.Name,
		result.Description,
		result.Price,
		result.CreatedAt,
	)

	err = c.RabbitmqProducer.PublishMessage(ctx, productCreated, nil)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in publishing ProductCreated integration_events event",
		)
	}

	c.Log.Infow(
		fmt.Sprintf(
			"ProductCreated message with messageId %#q published to the rabbitmq broker",
			productCreated.MessageID,
		),
		logger.Fields{messageIDLogField: productCreated.MessageID},
	)

	createProductResult = &CreateProductResponseDto{
		ProductID: product.ID,
	}

	c.Log.Infow(
		fmt.Sprintf(
			"product with id '%s' created",
			command.ProductID,
		),
		logger.Fields{
			"Id":        command.ProductID,
			"MessageId": productCreated.MessageID,
		},
	)

	return createProductResult, err
}
