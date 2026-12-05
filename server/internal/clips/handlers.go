package clips

import (
	"net/http"
	"strconv"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/server/internal/authctx"
	"github.com/dagim-mante/Clip-Sync/server/internal/httpx"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type Handlers struct {
	svc *Service
}

func NewHandler(svc *Service) *Handlers {
	return &Handlers{svc: svc}
}

func (h *Handlers) Register(g *echo.Group) {
	g.GET("/", h.history)
	g.POST("/", h.createClip)
	g.GET("/sync", h.sync)
	g.DELETE("/:id", h.delete)
}

func (h *Handlers) history(c *echo.Context) error {
	p, err := authctx.Get(c, "principal")
	if err != nil {
		return err
	}

	resp, err := h.svc.History(c.Request().Context(), p)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *Handlers) createClip(c *echo.Context) error {
	p, err := authctx.Get(c, "principal")
	if err != nil {
		return err
	}

	var req protocol.CreateClipReq
	if err := httpx.Bind(c, &req); err != nil {
		return err
	}

	if err := c.Validate(req); err != nil {
		return err
	}

	resp, err := h.svc.Create(c.Request().Context(), p, req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, resp)
}

func (h *Handlers) sync(c *echo.Context) error {
	p, err := authctx.Get(c, "principal")
	if err != nil {
		return err
	}

	after, err := parseInt(c.QueryParam("after"), 0)
	if err != nil || after < 0 {
		return apperr.BadRequest("invalid_query", "after must be a non-negative integer")
	}

	limit, err := parseInt(c.QueryParam("limit"), DefaultSyncLimit)
	if err != nil || limit < 0 {
		return apperr.BadRequest("invalid_query", "limit must be an integer")
	}

	resp, err := h.svc.Sync(c.Request().Context(), p, after, int(limit))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *Handlers) delete(c *echo.Context) error {
	p, err := authctx.Get(c, "principal")
	if err != nil {
		return err
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperr.ErrNotFound
	}

	err = h.svc.Delete(c.Request().Context(), p, id)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func parseInt(s string, def int64) (int64, error) {
	if s == "" {
		return def, nil
	}
	return strconv.ParseInt(s, 10, 64)
}
