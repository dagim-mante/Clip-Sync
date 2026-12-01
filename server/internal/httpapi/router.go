package httpapi

import (
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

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
	e.GET("/health", health(d.DB))

	// create /v1 group
	v1 := e.Group("/v1")

	// password hashing is expensive, so rate-limit the public auth routes per IP
	limiter := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(
		middleware.RateLimiterMemoryStoreConfig{
			Rate: 0.5, Burst: 10, ExpiresIn: 5 * time.Minute,
		}))
	d.Auth.RegisterPublic(v1.Group("/auth", limiter))

	return e
}
