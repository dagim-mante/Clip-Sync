package authctx

import (
	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type Principal struct {
	UserID   uuid.UUID
	DeviceID uuid.UUID
}

const key = "principal"

func Set(c *echo.Context, principal Principal) {
	c.Set(key, principal)
}

func Get(c *echo.Context, key string) (Principal, error) {
	p, ok := c.Get(key).(Principal)
	if !ok {
		return Principal{}, apperr.ErrUnauthorized
	}
	return p, nil
}
