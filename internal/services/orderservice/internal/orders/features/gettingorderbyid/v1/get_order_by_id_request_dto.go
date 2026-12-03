package gettingorderbyidv1

import uuid "github.com/satori/go.uuid"

type GetOrderByIDRequestDto struct {
	ID uuid.UUID `param:"id" json:"-"`
}
