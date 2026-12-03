//go:build unit
// +build unit

package v1

import (
	"fmt"
	"net/http"
	"testing"

	"emperror.dev/errors"
	"github.com/brianvoe/gofakeit/v6"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/cqrs"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/gormdbcontext"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/data/datamodels"
	updatingoroductsv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/features/updatingproduct/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/fxparams"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/testfixtures/unittestfixtures"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type updateProductHandlerUnitTests struct {
	*unittestfixtures.UnitTestSharedFixture
	handler cqrs.RequestHandlerWithRegisterer[*updatingoroductsv1.UpdateProduct, *mediatr.Unit]
}

func TestUpdateProductHandlerUnit(t *testing.T) {
	suite.Run(
		t,
		&updateProductHandlerUnitTests{
			UnitTestSharedFixture: unittestfixtures.NewUnitTestSharedFixture(t),
		},
	)
}

func (c *updateProductHandlerUnitTests) SetupTest() {
	// call base `SetupTest hook` before running child hook
	c.UnitTestSharedFixture.SetupTest()
	c.handler = updatingoroductsv1.NewUpdateProductHandler(
		productfxparams.ProductHandlerParams{
			CatalogsDBContext: c.CatalogDBContext,
			Tracer:            c.Tracer,
			RabbitmqProducer:  c.Bus,
			Log:               c.Log,
			Mapper:            c.Mapper,
		},
	)
}

func (c *updateProductHandlerUnitTests) TearDownTest() {
	// call base `TearDownTest hook` before running child hook
	c.UnitTestSharedFixture.TearDownTest()
}

func (c *updateProductHandlerUnitTests) Test_Handle_Should_Update_Product_With_Valid_Data() {
	existing := c.Products[0]

	updateProductCommand, err := updatingoroductsv1.NewUpdateProductWithValidation(
		existing.ID,
		gofakeit.Name(),
		gofakeit.EmojiDescription(),
		existing.Price,
	)
	c.Require().NoError(err)

	c.BeginTx()
	_, err = c.handler.Handle(c.Ctx, updateProductCommand)
	c.CommitTx()

	c.Require().NoError(err)

	updatedProduct, err := gormdbcontext.FindDataModelByID[*datamodels.ProductDataModel](
		c.Ctx,
		c.CatalogDBContext,
		updateProductCommand.ProductID,
	)
	c.Require().NoError(err)

	c.Assert().Equal(updatedProduct.ID, updateProductCommand.ProductID)
	c.Assert().Equal(updatedProduct.Name, updateProductCommand.Name)
	c.Bus.AssertNumberOfCalls(c.T(), "PublishMessage", 1)
}

func (c *updateProductHandlerUnitTests) Test_Handle_Should_Return_Error_For_NotFound_Item() {
	id := uuid.NewV4()

	command, err := updatingoroductsv1.NewUpdateProductWithValidation(
		id,
		gofakeit.Name(),
		gofakeit.EmojiDescription(),
		gofakeit.Price(150, 6000),
	)
	c.Require().NoError(err)

	c.BeginTx()
	_, err = c.handler.Handle(c.Ctx, command)
	c.CommitTx()

	c.Bus.AssertNumberOfCalls(c.T(), "PublishMessage", 0)
	c.True(customErrors.IsApplicationError(err, http.StatusNotFound))
	c.ErrorContains(
		err,
		fmt.Sprintf("product with id `%s` not found", id.String()),
	)
}

func (c *updateProductHandlerUnitTests) Test_Handle_Should_Return_Error_For_Error_In_Bus() {
	existing := c.Products[0]

	updateProductCommand, err := updatingoroductsv1.NewUpdateProductWithValidation(
		existing.ID,
		gofakeit.Name(),
		gofakeit.EmojiDescription(),
		existing.Price,
	)
	c.Require().NoError(err)

	// override called mock
	// https://github.com/stretchr/testify/issues/558
	c.Bus.Mock.ExpectedCalls = nil
	c.Bus.On("PublishMessage", mock.Anything, mock.Anything, mock.Anything).
		Once().
		Return(errors.New("error in the publish message"))

	c.BeginTx()
	_, err = c.handler.Handle(c.Ctx, updateProductCommand)
	c.CommitTx()

	c.Bus.AssertNumberOfCalls(c.T(), "PublishMessage", 1)
	c.ErrorContains(err, "error in the publish message")
	c.ErrorContains(err, "error in publishing 'ProductUpdated' message")
}
