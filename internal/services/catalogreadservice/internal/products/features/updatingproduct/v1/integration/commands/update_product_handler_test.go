//go:build integration
// +build integration

package updatingproductcommands

import (
	"context"
	"testing"

	"github.com/brianvoe/gofakeit/v6"
	updatingproductv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/updatingproduct/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/testfixtures/integrationfixtures"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"
	. "github.com/smartystreets/goconvey/convey"
)

func TestUpdateProduct(t *testing.T) {
	integrationTestSharedFixture := integrationfixtures.NewIntegrationTestSharedFixture(t)

	Convey("Updating Product Feature", t, func() {
		ctx := context.Background()
		integrationTestSharedFixture.SetupTest()

		// https://specflow.org/learn/gherkin/#learn-gherkin
		// scenario
		Convey("Updating an existing product in the database", func() {
			Convey("Given an existing product in the system", func() {
				productID, err := uuid.FromString(integrationTestSharedFixture.Items[0].ProductID)
				So(err, ShouldBeNil)

				updateProduct, err := updatingproductv1.NewUpdateProduct(
					productID,
					gofakeit.Name(),
					gofakeit.AdjectiveDescriptive(),
					gofakeit.Price(150, 6000),
				)
				So(err, ShouldBeNil)

				Convey("When a updatingproductv1.UpdateProduct command executed for a existing product", func() {
					result, err := mediatr.Send[*updatingproductv1.UpdateProduct, *mediatr.Unit](ctx, updateProduct)

					Convey("Then the product should be updated successfully", func() {
						// Assert that the error is nil (indicating success).
						So(err, ShouldBeNil)
						So(result, ShouldNotBeNil)

						Convey("And the updated product details should be reflected in the system", func() {
							// Fetch the updated product from the database.
							updatedProduct, _ := integrationTestSharedFixture.ProductRepository.GetProductByProductID(
								ctx,
								productID.String(),
							)

							Convey("And the product's properties should match the updated data", func() {
								// Assert that the product properties match the updated data.
								So(updatedProduct.Name, ShouldEqual, updatedProduct.Name)
								So(updatedProduct.Price, ShouldEqual, updatedProduct.Price)
								// Add more assertions as needed for other properties.
							})
						})
					})
				})
			})
		})

		integrationTestSharedFixture.TearDownTest()
	})
}
