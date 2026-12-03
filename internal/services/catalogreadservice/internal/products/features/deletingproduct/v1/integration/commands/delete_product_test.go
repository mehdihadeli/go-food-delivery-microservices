//go:build integration
// +build integration

package deletingproductcommands

import (
	"context"
	"testing"

	deletingproductv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/deletingproduct/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/testfixtures/integrationfixtures"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"
	. "github.com/smartystreets/goconvey/convey"
)

func TestDeleteProduct(t *testing.T) {
	integrationTestSharedFixture := integrationfixtures.NewIntegrationTestSharedFixture(
		t,
	)

	Convey("Deleting Product Feature", t, func() {
		ctx := context.Background()
		integrationTestSharedFixture.SetupTest()

		// https://specflow.org/learn/gherkin/#learn-gherkin
		// scenario
		Convey("Deleting an existing product from the database", func() {
			Convey("Given an existing product in the mongo database", func() {
				productId, err := uuid.FromString(
					integrationTestSharedFixture.Items[0].ProductID,
				)
				So(err, ShouldBeNil)

				command, err := deletingproductv1.NewDeleteProduct(productId)
				So(err, ShouldBeNil)

				Convey("When we execute the deletingproductv1.DeleteProduct command", func() {
					result, err := mediatr.Send[*deletingproductv1.DeleteProduct, *mediatr.Unit](
						context.Background(),
						command,
					)

					Convey(
						"Then the product should be deleted successfully in mongo database",
						func() {
							So(err, ShouldBeNil)
							So(result, ShouldNotBeNil)

							Convey(
								"And the product should no longer exist in the system",
								func() {
									deletedProduct, _ := integrationTestSharedFixture.ProductRepository.GetProductByProductID(
										ctx,
										productId.String(),
									)
									So(deletedProduct, ShouldBeNil)
								},
							)
						},
					)
				})
			})
		})

		integrationTestSharedFixture.TearDownTest()
	})
}
