package searchingproductv1

import (
	"net/http"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/cqrs"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	searchingproductv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/features/searchingproduct/v1"
	productfxparams "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/fxparams"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/testfixtures/unittestfixtures"
	"github.com/stretchr/testify/suite"
)

type searchProductsHandlerUnitTests struct {
	*unittestfixtures.UnitTestSharedFixture
	handler cqrs.RequestHandlerWithRegisterer[*searchingproductv1.SearchProducts, *searchingproductv1.SearchProductsResponseDto]
}

func TestSearchProductsUnit(t *testing.T) {
	t.Parallel()

	suite.Run(
		t,
		&searchProductsHandlerUnitTests{
			UnitTestSharedFixture: unittestfixtures.NewUnitTestSharedFixture(t),
		},
	)
}

func (c *searchProductsHandlerUnitTests) SetupTest() {
	// call base SetupTest hook before running child hook
	c.UnitTestSharedFixture.SetupTest()
	c.handler = searchingproductv1.NewSearchProductsHandler(
		productfxparams.ProductHandlerParams{
			CatalogsDBContext: c.CatalogDBContext,
			Tracer:            c.Tracer,
			RabbitmqProducer:  c.Bus,
			Log:               c.Log,
			Mapper:            c.Mapper,
		})
}

func (c *searchProductsHandlerUnitTests) TearDownTest() {
	// call base TearDownTest hook before running child hook
	c.UnitTestSharedFixture.TearDownTest()
}

func (c *searchProductsHandlerUnitTests) Test_Handle_Should_Return_Products_Successfully() {
	query, err := searchingproductv1.NewSearchProductsWithValidation(
		c.Products[0].Name,
		utils.NewListQuery(10, 1),
	)
	c.Require().NoError(err)

	res, err := c.handler.Handle(c.Ctx, query)
	c.Require().NoError(err)
	c.NotNil(res)
	c.NotEmpty(res.Products)
	c.Equal(len(res.Products.Items), 1)
}

func (c *searchProductsHandlerUnitTests) Test_Handle_Should_Return_Error_For_Mapping_List_Result() {
	query, err := searchingproductv1.NewSearchProductsWithValidation(
		c.Products[0].Name,
		utils.NewListQuery(10, 1),
	)
	c.Require().NoError(err)

	c.Mapper.ClearMappings()

	res, err := c.handler.Handle(c.Ctx, query)
	c.Require().Error(err)
	c.True(customErrors.IsApplicationError(err, http.StatusInternalServerError))
	c.Nil(res)
}
