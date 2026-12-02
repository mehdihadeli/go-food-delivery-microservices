package productmappings

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productdtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productmodels"
)

func ConfigureProductsMappings() error {
	err := mapper.CreateMap[*productmodels.Product, *productdtos.ProductDto]()
	if err != nil {
		return err
	}

	err = mapper.CreateMap[*productmodels.Product, *productmodels.Product]()
	if err != nil {
		return err
	}

	return nil
}
