package submittingorderdomainevents

import (
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	uuid "github.com/satori/go.uuid"
)

type OrderSubmittedV1 struct {
	OrderID uuid.UUID `json:"orderId" bson:"orderId,omitempty"`
}

func NewSubmitOrderV1(orderID uuid.UUID) (*OrderSubmittedV1, error) {
	if orderID == uuid.Nil {
		return nil, customErrors.NewDomainError(fmt.Sprintf("orderId {%s} is invalid", orderID))
	}

	event := OrderSubmittedV1{OrderID: orderID}

	return &event, nil
}
