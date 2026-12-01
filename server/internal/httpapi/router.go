package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// Deps to router passed by main
type Deps struct {
	Pool *pgxpool.Pool
	Auth interface {
		RegisterPublic(g *echo.Group)
	}
}

func New(d Deps) *echo.Echo {
	// create echo router
	e := echo.New()

	// add middlewares
	e.Use(middleware.Recover())
	e.Use(middleware.RequestLogger())
	e.Use(middleware.RequestID())
	e.Use(middleware.BodyLimit(1 << 20))

	// register routes

	// public routes
	e.GET("/health", func(c *echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
		defer cancel()

		if err := d.Pool.Ping(ctx); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		}

		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	d.Auth.RegisterPublic(e.Group("/v1/auth"))

	return e
}
