package gettingproductbyidv1

import "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productdtos"

type GetProductByIDResponseDto struct {
	Product *productdtos.ProductDto `json:"product"`
}
