package httpapi

import (
	"log/slog"
	"time"

	"github.com/dagim-mante/Clip-Sync/server/internal/httpx"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func New(d Deps) *echo.Echo {
	// create echo router
	e := echo.New()

	// add middlewares
	e.Use(middleware.Recover())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:   true,
		LogURI:      true,
		LogStatus:   true,
		LogLatency:  true,
		HandleError: false, // the logger must not call the error handler itself
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			attrs := []any{
				"method", v.Method,
				"uri", v.URI,
				"status", v.Status,
				"latency", v.Latency,
			}
			if v.Error != nil {
				slog.Warn("request", append(attrs, "err", v.Error)...)
			} else {
				slog.Info("request", attrs...)
			}
			return nil
		},
	}))
	e.Use(middleware.RequestID())
	e.Use(middleware.BodyLimit(1 << 20))

	// add custom validator
	cv := httpx.NewCustomValidator()
	e.Validator = cv

	// add custom error handler
	e.HTTPErrorHandler = httpx.ErrorHandler(slog.Default())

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
	d.Auth.RegisterProtected(v1.Group("", d.RequireAuth))
	d.Devices.Register(v1.Group("/devices", d.RequireAuth))
	d.Clips.Register(v1.Group("/clips", d.RequireAuth))
	return e
}
