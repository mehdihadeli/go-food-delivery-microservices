package deletingproductv1

import (
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	uuid "github.com/satori/go.uuid"
)

type DeleteProduct struct {
	ProductID uuid.UUID
}

func NewDeleteProduct(productID uuid.UUID) (*DeleteProduct, error) {
	delProduct := &DeleteProduct{ProductID: productID}
	if err := delProduct.Validate(); err != nil {
		return nil, err
	}

	return delProduct, nil
}

func (p *DeleteProduct) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.ProductID, validation.Required, is.UUIDv4))
}
