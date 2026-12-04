package auth

import (
	"strings"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/server/internal/authctx"
	"github.com/labstack/echo/v5"
)

func (s *Service) Middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			h := c.Request().Header.Get("Authorization")
			const prefix = "Bearer "
			if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
				return apperr.ErrUnauthorized
			}
			p, err := s.ParseAccess(h[len(prefix):])
			if err != nil {
				return err
			}

			authctx.Set(c, p)
			return next(c)
		}
	}
}
