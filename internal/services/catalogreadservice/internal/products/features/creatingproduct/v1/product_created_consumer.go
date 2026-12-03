package creatingproductv1

import (
	"context"
	"fmt"

	"emperror.dev/errors"
	"github.com/go-playground/validator"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/contracts/productsv1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/consumer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-mediatr"
)

type productCreatedConsumer struct {
	logger    logger.Logger
	validator *validator.Validate
	tracer    tracing.AppTracer
}

func NewProductCreatedConsumer(
	log logger.Logger,
	validate *validator.Validate,
	tracer tracing.AppTracer,
) consumer.Handler {
	return &productCreatedConsumer{
		logger:    log,
		validator: validate,
		tracer:    tracer,
	}
}

func (c *productCreatedConsumer) Handle(
	ctx context.Context,
	consumeContext types.MessageConsumeContext,
) error {
	product, ok := consumeContext.Message().(*productsv1.ProductCreatedV1)
	if !ok {
		return errors.New("error in casting message to productsv1.ProductCreatedV1")
	}

	command, err := NewCreateProduct(
		product.ProductID,
		product.Name,
		product.Description,
		product.Price,
		product.CreatedAt,
	)
	if err != nil {
		validationErr := customErrors.NewValidationErrorWrap(
			err,
			"command validation failed",
		)

		return validationErr
	}

	_, err = mediatr.Send[*CreateProduct, *CreateProductResponseDto](
		ctx,
		command,
	)
	if err != nil {
		return errors.WithMessage(
			err,
			fmt.Sprintf(
				"error in sending CreateProduct with id: {%s}",
				command.ProductID,
			),
		)
	}

	c.logger.Info("Product consumer handled.")

	return err
}
