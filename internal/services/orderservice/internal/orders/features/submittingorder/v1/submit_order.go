package submittingorderv1

import (
	uuid "github.com/satori/go.uuid"
)

type SubmitOrder struct {
	OrderID uuid.UUID `validate:"required"`
}

func NewSubmitOrder(orderID uuid.UUID) *SubmitOrder {
	return &SubmitOrder{OrderID: orderID}
}
