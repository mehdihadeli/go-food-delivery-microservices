//go:build e2e
// +build e2e

package creatingordere2e

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/gavv/httpexpect/v2"
	customTypes "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/customtypes"
	creatingorderv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/testfixtures/integrationfixtures"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var integrationFixture *integrationfixtures.IntegrationTestSharedFixture

func TestCreateOrder(t *testing.T) {
	RegisterFailHandler(Fail)
	integrationFixture = integrationfixtures.NewIntegrationTestSharedFixture(t)
	RunSpecs(t, "CreateOrder Endpoint EndToEnd Tests")
}

var _ = Describe("CreateOrder Feature", func() {
	var (
		ctx     context.Context
		request *creatingorderv1.CreateOrderRequestDto
	)

	_ = BeforeEach(func() {
		ctx = context.Background()

		By("Seeding the required data")
		integrationFixture.SetupTest()
	})

	_ = AfterEach(func() {
		By("Cleanup test data")
		integrationFixture.TearDownTest()
	})

	// "Scenario" for testing the creation of an order with valid input
	Describe("Create new order return created status with valid input", func() {
		BeforeEach(func() {
			request = &creatingorderv1.CreateOrderRequestDto{
				AccountEmail:    gofakeit.Email(),
				DeliveryAddress: gofakeit.Address().Address,
				DeliveryTime:    customTypes.CustomTime(time.Now()),
				ShopItems: []*ordersdtosv1.ShopItemDto{
					{
						Quantity:    uint64(gofakeit.Number(1, 10)),
						Description: gofakeit.AdjectiveDescriptive(),
						Price:       gofakeit.Price(100, 10000),
						Title:       gofakeit.Name(),
					},
				},
			}
		})
		// "When" step for making a request to create an order
		When("A valid request is made to create an order", func() {
			It("Should returns a StatusCreated response", func() {
				// Create an HTTPExpect instance and make the request
				expect := httpexpect.Default(GinkgoT(), integrationFixture.BaseAddress)
				expect.POST("orders").
					WithContext(ctx).
					WithJSON(request).
					Expect().
					Status(http.StatusCreated)
			})
		})
	})
})
