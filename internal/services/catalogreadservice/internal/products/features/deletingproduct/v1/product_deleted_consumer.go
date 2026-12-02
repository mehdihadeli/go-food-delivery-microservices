package deletingproductv1

import (
	"context"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/contracts/productsv1"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/consumer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"

	"emperror.dev/errors"
	"github.com/go-playground/validator"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"
)

type productDeletedConsumer struct {
	logger    logger.Logger
	validator *validator.Validate
	tracer    tracing.AppTracer
}

func NewProductDeletedConsumer(
	logger logger.Logger,
	validator *validator.Validate,
	tracer tracing.AppTracer,
) consumer.ConsumerHandler {
	return &productDeletedConsumer{
		logger:    logger,
		validator: validator,
		tracer:    tracer,
	}
}

func (c *productDeletedConsumer) Handle(
	ctx context.Context,
	consumeContext types.MessageConsumeContext,
) error {
	message, ok := consumeContext.Message().(*productsv1.ProductDeletedV1)
	if !ok {
		return errors.New("error in casting message to productsv1.ProductDeletedV1")
	}

	productUUID, err := uuid.FromString(message.ProductId)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"error in the converting uuid",
		)

		return badRequestErr
	}

	command, err := NewDeleteProduct(productUUID)
	if err != nil {
		validationErr := customErrors.NewValidationErrorWrap(
			err,
			"command validation failed",
		)

		return validationErr
	}

	_, err = mediatr.Send[*DeleteProduct, *mediatr.Unit](ctx, command)

	c.logger.Info("productDeletedConsumer executed successfully.")

	return err
}
