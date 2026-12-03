package updatingproductv1

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	uuid "github.com/satori/go.uuid"
)

const (
	maxNameLength        = 255
	maxDescriptionLength = 5000
	logFieldID           = "Id"
)

type UpdateProduct struct {
	ProductID   uuid.UUID
	Name        string
	Description string
	Price       float64
	UpdatedAt   time.Time
}

func NewUpdateProduct(productID uuid.UUID, name, description string, price float64) (*UpdateProduct, error) {
	product := &UpdateProduct{
		ProductID:   productID,
		Name:        name,
		Description: description,
		Price:       price,
		UpdatedAt:   time.Now(),
	}
	if err := product.Validate(); err != nil {
		return nil, err
	}

	return product, nil
}

func (p *UpdateProduct) Validate() error {
	return validation.ValidateStruct(p, validation.Field(&p.ProductID, validation.Required, is.UUIDv4),
		validation.Field(&p.Name, validation.Required, validation.Length(0, maxNameLength)),
		validation.Field(&p.Description, validation.Required, validation.Length(0, maxDescriptionLength)),
		validation.Field(&p.Price, validation.Required, validation.Min(0.0)),
		validation.Field(&p.UpdatedAt, validation.Required),
	)
}
