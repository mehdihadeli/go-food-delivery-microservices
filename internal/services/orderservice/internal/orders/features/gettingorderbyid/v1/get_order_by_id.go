package gettingorderbyidv1

import (
	validation "github.com/go-ozzo/ozzo-validation"
	uuid "github.com/satori/go.uuid"
)

type GetOrderByID struct {
	ID uuid.UUID
}

func NewGetOrderByID(id uuid.UUID) (*GetOrderByID, error) {
	query := &GetOrderByID{ID: id}

	err := query.Validate()
	if err != nil {
		return nil, err
	}

	return query, nil
}

func (g GetOrderByID) Validate() error {
	return validation.ValidateStruct(&g,
		validation.Field(&g.ID, validation.Required),
	)
}
