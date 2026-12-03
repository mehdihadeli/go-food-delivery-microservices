package health

import (
	"net/http"

	"github.com/labstack/echo/v4"
	contracts2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/contracts"
)

type CheckEndpoint struct {
	service    contracts2.HealthService
	echoServer contracts.EchoHTTPServer
}

func NewHealthCheckEndpoint(
	service contracts2.HealthService,
	server contracts.EchoHTTPServer,
) *CheckEndpoint {
	return &CheckEndpoint{service: service, echoServer: server}
}

func (s *CheckEndpoint) RegisterEndpoints() {
	s.echoServer.GetEchoInstance().GET("health", s.checkHealth)
}

func (s *CheckEndpoint) checkHealth(c echo.Context) error {
	check := s.service.CheckHealth(c.Request().Context())
	if !check.AllUp() {
		return c.JSON(http.StatusServiceUnavailable, check)
	}

	return c.JSON(http.StatusOK, check)
}
