package creatingproductv1

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	uuid "github.com/satori/go.uuid"
)

const (
	minFieldLength       = 3
	maxNameLength        = 250
	maxDescriptionLength = 500
)

type CreateProduct struct {
	// we generate id ourselves because auto generate mongo string id column with type _id is not an uuid
	ID          string
	ProductID   string
	Name        string
	Description string
	Price       float64
	CreatedAt   time.Time
}

func NewCreateProduct(
	productID string,
	name string,
	description string,
	price float64,
	createdAt time.Time,
) (*CreateProduct, error) {
	command := &CreateProduct{
		ID:          uuid.NewV4().String(),
		ProductID:   productID,
		Name:        name,
		Description: description,
		Price:       price,
		CreatedAt:   createdAt,
	}
	if err := command.Validate(); err != nil {
		return nil, err
	}

	return command, nil
}

func (p *CreateProduct) Validate() error {
	return validation.ValidateStruct(p, validation.Field(&p.ID, validation.Required),
		validation.Field(&p.ProductID, validation.Required),
		validation.Field(&p.Name, validation.Required, validation.Length(minFieldLength, maxNameLength)),
		validation.Field(&p.Description, validation.Required, validation.Length(minFieldLength, maxDescriptionLength)),
		validation.Field(&p.Price, validation.Required),
		validation.Field(&p.CreatedAt, validation.Required))
}
