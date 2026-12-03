//go:build integration
// +build integration

package deletingproductevents

import (
	"context"
	"testing"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/contracts/productsv1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/messaging"
	testUtils "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productmodels"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/testfixtures/integrationfixtures"
	uuid "github.com/satori/go.uuid"
	. "github.com/smartystreets/goconvey/convey"
)

func TestProductDeleted(t *testing.T) {
	// Setup and initialization code here.
	integrationTestSharedFixture := integrationfixtures.NewIntegrationTestSharedFixture(t)
	// in test mode we set rabbitmq `AutoStart=false` in configuration in rabbitmqOptions, so we should run rabbitmq bus manually
	integrationTestSharedFixture.Bus.Start(context.Background())
	// wait for consumers ready to consume before publishing messages, preparation background workers takes a bit time (for preventing messages lost)
	time.Sleep(1 * time.Second)

	Convey("Product Deleted Feature", t, func() {
		ctx := context.Background()
		// will execute with each subtest
		integrationTestSharedFixture.SetupTest()

		// https://specflow.org/learn/gherkin/#learn-gherkin
		// scenario
		Convey("Consume ProductDeleted event by consumer", func() {
			event := &productsv1.ProductDeletedV1{
				Message:   types.NewMessage(uuid.NewV4().String()),
				ProductID: integrationTestSharedFixture.Items[0].ProductID,
			}
			// check for consuming `ProductDeletedV1` message with existing consumer
			hypothesis := messaging.ShouldConsume[*productsv1.ProductDeletedV1](
				ctx,
				integrationTestSharedFixture.Bus,
				nil,
			)

			Convey("When a ProductDeleted event consumed", func() {
				err := integrationTestSharedFixture.Bus.PublishMessage(
					ctx,
					event,
					nil,
				)
				So(err, ShouldBeNil)

				Convey("Then it should consume the ProductDeleted event", func() {
					hypothesis.Validate(ctx, "there is no consumed message", 30*time.Second)
				})
			})
		})

		// https://specflow.org/learn/gherkin/#learn-gherkin
		// scenario
		Convey("Delete product in mongo database when a ProductDeleted event consumed", func() {
			event := &productsv1.ProductDeletedV1{
				Message:   types.NewMessage(uuid.NewV4().String()),
				ProductID: integrationTestSharedFixture.Items[0].ProductID,
			}

			Convey("When a ProductDeleted event consumed", func() {
				err := integrationTestSharedFixture.Bus.PublishMessage(
					ctx,
					event,
					nil,
				)
				So(err, ShouldBeNil)

				Convey("It should delete product in the mongo database", func() {
					ctx := context.Background()

					productDeleted := &productsv1.ProductDeletedV1{
						Message:   types.NewMessage(uuid.NewV4().String()),
						ProductID: integrationTestSharedFixture.Items[0].ProductID,
					}

					err := integrationTestSharedFixture.Bus.PublishMessage(ctx, productDeleted, nil)
					So(err, ShouldBeNil)

					var p *productmodels.Product

					So(testUtils.WaitUntilConditionMet(func() bool {
						p, err = integrationTestSharedFixture.ProductRepository.GetProductByProductID(
							ctx,
							integrationTestSharedFixture.Items[0].ProductID,
						)
						So(err, ShouldBeNil)

						return p == nil
					}), ShouldBeNil)

					So(p, ShouldBeNil)
				})
			})
		})

		integrationTestSharedFixture.TearDownTest()
	})

	integrationTestSharedFixture.Log.Info("TearDownSuite started")
	integrationTestSharedFixture.Bus.Stop()
	time.Sleep(1 * time.Second)
}
