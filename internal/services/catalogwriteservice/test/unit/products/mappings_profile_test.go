//go:build unit
// +build unit

package products

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	dtoV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtosv1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/testfixtures/unittestfixtures"
	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/suite"
)

type mappingProfileUnitTests struct {
	*unittestfixtures.UnitTestSharedFixture
}

func TestMappingProfileUnit(t *testing.T) {
	suite.Run(
		t,
		&mappingProfileUnitTests{UnitTestSharedFixture: unittestfixtures.NewUnitTestSharedFixture(t)},
	)
}

func (m *mappingProfileUnitTests) Test_Mappings() {
	productModel := &productmodels.Product{
		ID:          uuid.NewV4(),
		Name:        gofakeit.Name(),
		CreatedAt:   time.Now(),
		Description: gofakeit.EmojiDescription(),
		Price:       gofakeit.Price(100, 1000),
	}

	productDto := &dtoV1.ProductDto{
		ID:          uuid.NewV4(),
		Name:        gofakeit.Name(),
		CreatedAt:   time.Now(),
		Description: gofakeit.EmojiDescription(),
		Price:       gofakeit.Price(100, 1000),
	}

	m.Run("Should_Map_Product_To_ProductDto", func() {
		d, err := mapper.Map[*dtoV1.ProductDto](m.Mapper, productModel)
		m.Require().NoError(err)
		m.Equal(productModel.ID, d.ID)
		m.Equal(productModel.Name, d.Name)
	})

	m.Run("Should_Map_Nil_Product_To_ProductDto", func() {
		d, err := mapper.Map[*dtoV1.ProductDto](m.Mapper, *new(productmodels.Product))
		m.Require().NoError(err)
		m.Nil(d)
	})

	m.Run("Should_Map_ProductDto_To_Product", func() {
		d, err := mapper.Map[*productmodels.Product](m.Mapper, productDto)
		m.Require().NoError(err)
		m.Equal(productDto.ID, d.ID)
		m.Equal(productDto.Name, d.Name)
	})

	m.Run("Should_Map_Nil_ProductDto_To_Product", func() {
		d, err := mapper.Map[*productmodels.Product](m.Mapper, *new(dtoV1.ProductDto))
		m.Require().NoError(err)
		m.Nil(d)
	})
}
