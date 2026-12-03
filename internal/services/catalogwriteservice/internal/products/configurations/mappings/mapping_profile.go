package productmappings

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	datamodel "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/data/datamodels"
	dtoV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtosv1"
	productmodels "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/models"
	productsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/grpc/genproto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func ConfigureProductsMappings(m *mapper.Mapper) error {
	err := mapper.CreateMap[*productmodels.Product, *dtoV1.ProductDto](m)
	if err != nil {
		return err
	}

	err = mapper.CreateMap[*dtoV1.ProductDto, *productmodels.Product](m)
	if err != nil {
		return err
	}

	err = mapper.CreateMap[*datamodel.ProductDataModel, *productmodels.Product](m)
	if err != nil {
		return err
	}

	err = mapper.CreateMap[*productmodels.Product, *datamodel.ProductDataModel](m)
	if err != nil {
		return err
	}

	err = mapper.CreateCustomMap[*dtoV1.ProductDto, *productsService.Product](
		m,
		func(product *dtoV1.ProductDto) *productsService.Product {
			if product == nil {
				return nil
			}

			return &productsService.Product{
				ProductId:   product.ID.String(),
				Name:        product.Name,
				Description: product.Description,
				Price:       product.Price,
				CreatedAt:   timestamppb.New(product.CreatedAt),
				UpdatedAt:   timestamppb.New(product.UpdatedAt),
			}
		},
	)
	if err != nil {
		return err
	}

	err = mapper.CreateCustomMap(
		m,
		func(product *productmodels.Product) *productsService.Product {
			return &productsService.Product{
				ProductId:   product.ID.String(),
				Name:        product.Name,
				Description: product.Description,
				Price:       product.Price,
				CreatedAt:   timestamppb.New(product.CreatedAt),
				UpdatedAt:   timestamppb.New(product.UpdatedAt),
			}
		},
	)
	if err != nil {
		return err
	}

	return nil
}
