package httpapi

import (
	"context"

	"github.com/labstack/echo/v5"
)

// interface to pass pgxpool for health check endpoint
type Pinger interface {
	Ping(context.Context) error
}

// anything that can mount its routes on a group
type Regstrar interface {
	Register(*echo.Group)
}

type Deps struct {
	DB          Pinger
	RequireAuth echo.MiddlewareFunc
	Auth        interface {
		RegisterPublic(g *echo.Group)
		RegisterProtected(g *echo.Group)
	}
	Devices Regstrar
	Clips   Regstrar
}
