package gettingproductbyidv1

import (
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/cqrs"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	uuid "github.com/satori/go.uuid"
)

// https://echo.labstack.com/guide/request/
// https://github.com/go-playground/validator

type GetProductByID struct {
	cqrs.Query
	ProductID uuid.UUID
}

func NewGetProductByID(productID uuid.UUID) *GetProductByID {
	query := &GetProductByID{
		Query:     cqrs.NewQueryByT[GetProductByID](),
		ProductID: productID,
	}

	return query
}

func NewGetProductByIDWithValidation(productID uuid.UUID) (*GetProductByID, error) {
	query := NewGetProductByID(productID)
	if err := query.Validate(); err != nil {
		return nil, err
	}

	return query, nil
}

func (p *GetProductByID) Validate() error {
	err := validation.ValidateStruct(
		p,
		validation.Field(&p.ProductID, validation.Required, is.UUIDv4),
	)
	if err != nil {
		return customErrors.NewValidationErrorWrap(err, "validation error")
	}

	return nil
}
