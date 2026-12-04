package auth

import (
	"net/http"

	"github.com/dagim-mante/Clip-Sync/server/internal/authctx"
	"github.com/dagim-mante/Clip-Sync/server/internal/httpx"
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
	g.POST("/register", h.register)
	g.POST("/login", h.login)
	g.POST("/refresh", h.refresh)
	g.POST("/logout", h.logout)
}

func (h *Handler) RegisterProtected(g *echo.Group) {
	g.GET("/me", h.me)
}

func (h *Handler) register(c *echo.Context) error {
	var req protocol.RegisterReq
	if err := httpx.Bind(c, &req); err != nil {
		return err
	}

	if err := c.Validate(req); err != nil {
		return err
	}

	resp, err := h.svc.Register(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, resp)
}

func (h *Handler) login(c *echo.Context) error {
	var req protocol.LoginReq
	if err := httpx.Bind(c, &req); err != nil {
		return err
	}

	if err := c.Validate(req); err != nil {
		return err
	}

	resp, err := h.svc.Login(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) refresh(c *echo.Context) error {
	var req protocol.RefreshReq
	if err := httpx.Bind(c, &req); err != nil {
		return err
	}

	if err := c.Validate(req); err != nil {
		return err
	}

	resp, err := h.svc.Refresh(c.Request().Context(), req.RefreshToken)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusAccepted, resp)
}

func (h *Handler) logout(c *echo.Context) error {
	var req protocol.LogOutReq
	if err := httpx.Bind(c, &req); err != nil {
		return err
	}

	if err := c.Validate(req); err != nil {
		return err
	}

	if err := h.svc.Logout(c.Request().Context(), req.RefreshToken); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) me(c *echo.Context) error {
	p, err := authctx.Get(c, "principal")
	if err != nil {
		return err
	}

	resp, err := h.svc.Me(c.Request().Context(), p)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, resp)
}
