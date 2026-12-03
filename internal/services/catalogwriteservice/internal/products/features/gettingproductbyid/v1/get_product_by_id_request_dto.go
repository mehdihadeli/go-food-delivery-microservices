package gettingproductbyidv1

import uuid "github.com/satori/go.uuid"

// https://echo.labstack.com/guide/binding/
// https://echo.labstack.com/guide/request/
// https://github.com/go-playground/validator

// GetProductByIDRequestDto validation will handle in query level.
type GetProductByIDRequestDto struct {
	ProductID uuid.UUID `param:"id" json:"-"`
}
