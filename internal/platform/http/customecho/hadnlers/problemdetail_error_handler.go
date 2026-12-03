package handlers

import (
	"emperror.dev/errors"
	"github.com/labstack/echo/v4"
	problemDetails "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/problemdetails"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
)

func ProblemDetailErrorHandlerFunc(
	err error,
	c echo.Context,
	log logger.Logger,
) {
	var problem problemDetails.ProblemDetailErr

	// if error was not problem detail we will convert the error to a problem detail
	if ok := errors.As(err, &problem); !ok {
		problem = problemDetails.ParseError(err)
	}

	if !c.Response().Committed && problem != nil {
		// `WriteTo` will set `Response status code` to our problem details status
		if _, err := problemDetails.WriteTo(problem, c.Response()); err != nil {
			log.Error(err)
		}
	}
}
