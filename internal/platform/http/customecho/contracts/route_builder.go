package contracts

import "github.com/labstack/echo/v4"

type RouteBuilder struct {
	echo *echo.Echo
}

func NewRouteBuilder(e *echo.Echo) *RouteBuilder {
	return &RouteBuilder{echo: e}
}

func (r *RouteBuilder) RegisterRoutes(builder func(e *echo.Echo)) *RouteBuilder {
	builder(r.echo)

	return r
}

func (r *RouteBuilder) RegisterGroupFunc(groupName string, builder func(g *echo.Group)) *RouteBuilder {
	builder(r.echo.Group(groupName))

	return r
}

func (r *RouteBuilder) RegisterGroup(groupName string) *RouteBuilder {
	r.echo.Group(groupName)

	return r
}

func (r *RouteBuilder) Build() *echo.Echo {
	return r.echo
}
