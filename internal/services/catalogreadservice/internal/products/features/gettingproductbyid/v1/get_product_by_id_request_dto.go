package gettingproductbyidv1

import uuid "github.com/satori/go.uuid"

type GetProductByIdRequestDto struct {
	Id uuid.UUID `param:"id" json:"-"`
}
