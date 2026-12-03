package log

import (
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
)

const (
	statusKey    = "status"
	remoteIPKey  = "remote_ip"
	hostKey      = "host"
	userAgentKey = "user_agent"
	latencyKey   = "latency"
)

// EchoLogger returns echo middleware which will log incoming requests.
func EchoLogger(l logger.Logger, opts ...Option) echo.MiddlewareFunc {
	cfg := config{}
	for _, opt := range opts {
		opt.apply(&cfg)
	}

	if cfg.Skipper == nil {
		cfg.Skipper = middleware.DefaultSkipper
	}

	requestMiddleware := middleware.RequestLoggerWithConfig(
		middleware.RequestLoggerConfig{
			Skipper:          cfg.Skipper,
			LogRequestID:     true,
			LogRemoteIP:      true,
			LogHost:          true,
			LogMethod:        true,
			LogURI:           true,
			LogUserAgent:     true,
			LogStatus:        true,
			LogError:         true,
			LogLatency:       true,
			LogContentLength: true,
			LogResponseSize:  true,

			LogValuesFunc: func(_ echo.Context, v middleware.RequestLoggerValues) error {
				l.Infow(
					fmt.Sprintf(
						"[Request Middleware] REQUEST: uri: %v, status: %v\n",
						v.URI,
						v.Status,
					),
					logger.Fields{
						"uri":           v.URI,
						statusKey:       v.Status,
						"id":            v.RequestID,
						remoteIPKey:     v.RemoteIP,
						hostKey:         v.Host,
						"method":        v.Method,
						userAgentKey:    v.UserAgent,
						"error":         v.Error,
						latencyKey:      v.Latency.Nanoseconds(),
						"latency_human": v.Latency.String(),
						"bytes_in":      v.ContentLength,
						"bytes_out":     v.ResponseSize,
					},
				)

				return nil
			},
		},
	)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if cfg.Skipper(c) {
				return requestMiddleware(next)(c)
			}

			start := time.Now()

			err := requestMiddleware(next)(c)
			if err != nil {
				// handle echo error in this middleware and raise echo errorhandler func and our custom error handler
				// when we call c.Error more than once, `c.Response().Committed` becomes true and response doesn't write to client again in our error handler
				// Error will update response status with occurred error object status code
				c.Error(err)
			}

			req := c.Request()
			res := c.Response()

			fields := map[string]interface{}{
				remoteIPKey:  c.RealIP(),
				latencyKey:   time.Since(start).String(),
				hostKey:      req.Host,
				"request":    fmt.Sprintf("%s %s", req.Method, req.RequestURI),
				statusKey:    res.Status,
				"size":       res.Size,
				userAgentKey: req.UserAgent(),
			}

			id := req.Header.Get(echo.HeaderXRequestID)
			if id == "" {
				id = res.Header().Get(echo.HeaderXRequestID)
			}

			fields["request_id"] = id

			n := res.Status

			switch {
			case n >= http.StatusInternalServerError:
				l.Errorw(
					"EchoServer logger middleware: Server error",
					fields,
				)
			case n >= http.StatusBadRequest:
				l.Errorw(
					"EchoServer logger middleware: Client error",
					fields,
				)
			case n >= http.StatusMultipleChoices:
				l.Errorw(
					"EchoServer logger middleware: Redirection",
					fields,
				)
			default:
				l.Infow("EchoServer logger middleware: Success", fields)
			}

			return nil
		}
	}
}
