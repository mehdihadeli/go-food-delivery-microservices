package updatingproductv1

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	uuid "github.com/satori/go.uuid"
)

const (
	maxNameLength        = 255
	maxDescriptionLength = 5000
)

type UpdateProduct struct {
	ProductID   uuid.UUID
	Name        string
	Description string
	Price       float64
	UpdatedAt   time.Time
}

func NewUpdateProduct(
	productID uuid.UUID,
	name string,
	description string,
	price float64,
) *UpdateProduct {
	command := &UpdateProduct{
		ProductID:   productID,
		Name:        name,
		Description: description,
		Price:       price,
		UpdatedAt:   time.Now(),
	}

	return command
}

func NewUpdateProductWithValidation(
	productID uuid.UUID,
	name string,
	description string,
	price float64,
) (*UpdateProduct, error) {
	command := NewUpdateProduct(productID, name, description, price)
	if err := command.Validate(); err != nil {
		return nil, err
	}

	return command, nil
}

func (c *UpdateProduct) Validate() error {
	err := validation.ValidateStruct(
		c,
		validation.Field(&c.ProductID, validation.Required),
		validation.Field(
			&c.Name,
			validation.Required,
			validation.Length(0, maxNameLength),
		),
		validation.Field(
			&c.Description,
			validation.Required,
			validation.Length(0, maxDescriptionLength),
		),
		validation.Field(&c.Price, validation.Required, validation.Min(0.0)),
		validation.Field(&c.UpdatedAt, validation.Required),
	)
	if err != nil {
		return customErrors.NewValidationErrorWrap(err, "validation error")
	}

	return nil
}
