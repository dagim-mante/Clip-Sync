package auth

import (
	"net/http"

	"github.com/dagim-mante/Clip-Sync/shared/protocol"
	"github.com/labstack/echo/v5"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterPublic(g *echo.Group) {
	g.GET("/register", h.register)
}

func (h *Handler) register(c *echo.Context) error {
	resp, err := h.svc.Register(c.Request().Context(), protocol.RegisterReq{})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, resp)
}
