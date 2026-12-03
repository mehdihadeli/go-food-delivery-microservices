package gettingproductbyidv1

import dtoV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtosv1"

// https://echo.labstack.com/guide/response/
type GetProductByIDResponseDto struct {
	Product *dtoV1.ProductDto `json:"product"`
}
