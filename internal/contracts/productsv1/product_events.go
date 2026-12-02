// Package productsv1 holds the version 1 wire contract for product events.
//
// These structs are the only definition of the messages that travel between
// catalogwriteservice (producer) and catalogreadservice (consumer). Both
// services import this package, so a field rename or a changed JSON tag breaks
// the build on both sides at once instead of silently dropping data at runtime.
package productsv1

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"

	uuid "github.com/satori/go.uuid"
)

// ProductCreatedV1 is published after a product row is committed.
//
// The JSON tags are the wire format. They are deliberately spelled `productId`
// rather than `id`: the read model is keyed by the writer's product id, and a
// consumer that reads a differently named field stores an empty key. Both sides
// now share this file, so the two spellings cannot diverge again.
type ProductCreatedV1 struct {
	*types.Message
	ProductId   string    `json:"productId,omitempty"`
	Name        string    `json:"name,omitempty"`
	Description string    `json:"description,omitempty"`
	Price       float64   `json:"price,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

func NewProductCreatedV1(
	productId string,
	name string,
	description string,
	price float64,
	createdAt time.Time,
) *ProductCreatedV1 {
	return &ProductCreatedV1{
		Message:     types.NewMessage(uuid.NewV4().String()),
		ProductId:   productId,
		Name:        name,
		Description: description,
		Price:       price,
		CreatedAt:   createdAt,
	}
}

// ProductUpdatedV1 is published after an existing product is changed.
type ProductUpdatedV1 struct {
	*types.Message
	ProductId   string    `json:"productId,omitempty"`
	Name        string    `json:"name,omitempty"`
	Description string    `json:"description,omitempty"`
	Price       float64   `json:"price,omitempty"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func NewProductUpdatedV1(
	productId string,
	name string,
	description string,
	price float64,
	updatedAt time.Time,
) *ProductUpdatedV1 {
	return &ProductUpdatedV1{
		Message:     types.NewMessage(uuid.NewV4().String()),
		ProductId:   productId,
		Name:        name,
		Description: description,
		Price:       price,
		UpdatedAt:   updatedAt,
	}
}

// ProductDeletedV1 is published after a product is removed.
type ProductDeletedV1 struct {
	*types.Message
	ProductId string `json:"productId,omitempty"`
}

func NewProductDeletedV1(productId string) *ProductDeletedV1 {
	return &ProductDeletedV1{
		Message:   types.NewMessage(uuid.NewV4().String()),
		ProductId: productId,
	}
}
