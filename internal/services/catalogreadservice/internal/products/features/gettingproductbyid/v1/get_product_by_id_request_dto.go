package gettingproductbyidv1

import uuid "github.com/satori/go.uuid"

type GetProductByIDRequestDto struct {
	Id uuid.UUID `param:"id" json:"-"`
}
