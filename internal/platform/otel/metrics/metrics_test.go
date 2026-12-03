package metrics_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	customEcho "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/fxlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/metrics"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

func TestHealth(t *testing.T) {
	t.Parallel()

	gomega.RegisterFailHandler(ginkgo.Fail)

	ginkgo.RunSpecs(t, "/health suite")
}

var _ = ginkgo.Describe("/", ginkgo.Ordered, func() {
	var (
		url string
		err error
		res *http.Response
	)

	ginkgo.BeforeAll(func() {
		var cfg *metrics.Options

		fxtest.New(
			ginkgo.GinkgoT(),
			zap.Module(),
			fxlog.FxLogger(),
			config.Module(),
			customEcho.Module(),

			metrics.Module(),

			fx.Populate(&cfg),
		).RequireStart()

		url = fmt.Sprintf("http://%s:%s/metrics", cfg.Host, cfg.Port)
	})

	ginkgo.BeforeEach(func() {
		req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodGet, url, http.NoBody)
		gomega.Expect(reqErr).To(gomega.BeNil())

		res, err = http.DefaultClient.Do(req)
	})
	ginkgo.It("returns status OK", func() {
		gomega.Expect(err).To(gomega.BeNil())
		gomega.Expect(res.StatusCode).To(gomega.Equal(http.StatusOK))
	})

	ginkgo.It("returns how many requests were made", func() {
		b, err := io.ReadAll(res.Body)
		gomega.Expect(err).To(gomega.BeNil())

		gomega.Expect(
			b,
		).To(gomega.ContainSubstring(`promhttp_metric_handler_requests_total{code="200"} 1`))
	})
})
