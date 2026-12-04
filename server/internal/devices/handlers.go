package devices

import (
	"net/http"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/server/internal/authctx"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(g *echo.Group) {
	g.GET("/", h.listDevices)
	g.DELETE("/:id", h.revokeDevice)
}

func (h *Handler) listDevices(c *echo.Context) error {
	p, err := authctx.Get(c, "principal")
	if err != nil {
		return err
	}

	devs, err := h.svc.List(c.Request().Context(), p)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, devs)
}

func (h *Handler) revokeDevice(c *echo.Context) error {
	p, err := authctx.Get(c, "principal")
	if err != nil {
		return err
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperr.ErrNotFound
	}
	if err := h.svc.RevokeDevice(c.Request().Context(), p, id); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
