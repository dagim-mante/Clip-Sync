package devices

import (
	"net/http"
	"strings"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/server/internal/authctx"
	"github.com/dagim-mante/Clip-Sync/server/internal/httpx"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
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
	g.PUT("/:id", h.updateDeviceDetails)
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

func (h *Handler) updateDeviceDetails(c *echo.Context) error {
	p, err := authctx.Get(c, "principal")
	if err != nil {
		return err
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperr.ErrNotFound
	}

	var req protocol.UpdateDeviceReq
	if err := httpx.Bind(c, &req); err != nil {
		return err
	}

	req.DeviceName = strings.TrimSpace(req.DeviceName)
	if err := c.Validate(req); err != nil {
		return err
	}

	resp, err := h.svc.UpdateDeviceDetails(c.Request().Context(), p, req, id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusAccepted, resp)
}
