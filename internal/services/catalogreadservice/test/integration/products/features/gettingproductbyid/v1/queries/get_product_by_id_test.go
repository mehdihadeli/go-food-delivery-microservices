//go:build integration
// +build integration

package gettingproductbyidqueries

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/gettingproductbyid/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/testfixtures/integrationfixtures"

	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGetProductById(t *testing.T) {
	integrationTestSharedFixture := integrationfixtures.NewIntegrationTestSharedFixture(t)
	ctx := context.Background()

	Convey("Get Product by ID Feature", t, func() {
		integrationTestSharedFixture.SetupTest()

		knownProductID, err := uuid.FromString(integrationTestSharedFixture.Items[0].Id)
		unknownProductID := uuid.NewV4()
		So(err, ShouldBeNil)

		// https://specflow.org/learn/gherkin/#learn-gherkin
		// scenario
		Convey("Returning an existing product with valid Id from the database with correct properties", func() {
			Convey("Given a product with a known ID exists in the database", func() {
				query, err := gettingproductbyidv1.NewGetProductById(knownProductID)
				So(err, ShouldBeNil)

				Convey("When we execute gettingproductbyidv1.GetProductById query for a product with known ID", func() {
					result, err := mediatr.Send[*gettingproductbyidv1.GetProductById, *gettingproductbyidv1.GetProductByIdResponseDto](
						ctx,
						query,
					)

					Convey("Then it should retrieve product successfully", func() {
						So(result, ShouldNotBeNil)
						So(result.Product, ShouldNotBeNil)
						So(err, ShouldBeNil)

						Convey("And the retrieved product should have the correct ID", func() {
							// Assert that the retrieved product's ID matches the known ID.
							So(result.Product.Id, ShouldEqual, knownProductID.String())
						})

						Convey("And other product properties should be correct", func() {
							// Assert other properties of the retrieved product as needed.
						})
					})
				})
			})
		})

		Convey("Returning a NotFound error when product with specific id does not exist", func() {
			Convey("Given a product with a unknown ID in the database", func() {
				// Create a test context and an unknown product ID.

				query, err := gettingproductbyidv1.NewGetProductById(unknownProductID)
				So(err, ShouldBeNil)

				Convey("When gettingproductbyidv1.GetProductById executed for a product with an unknown ID", func() {
					result, err := mediatr.Send[*gettingproductbyidv1.GetProductById, *gettingproductbyidv1.GetProductByIdResponseDto](
						ctx,
						query,
					)

					Convey("Then the product should not be found and null result", func() {
						// Assert that the error indicates that the product was not found.
						So(result, ShouldBeNil)
						So(err, ShouldNotBeNil)
					})
				})
			})
		})

		integrationTestSharedFixture.TearDownTest()
	})
}
