package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
	"github.com/labstack/echo/v5"
)

func ErrorHandler(log *slog.Logger) func(c *echo.Context, err error) {
	return func(c *echo.Context, err error) {
		if resp, uerr := echo.UnwrapResponse(c.Response()); uerr == nil && resp.Committed {
			return
		}
		var ae *apperr.Error
		var he *echo.HTTPError

		switch {
		case errors.As(err, &ae):
			// expected error types
		case errors.As(err, &he):
			// http error types from echo
			ae = &apperr.Error{Status: he.Code, Code: httpCode(he.Code), Message: http.StatusText(he.Code)}
		default:
			ae = apperr.ErrInternal
		}

		if ae.Status >= 500 {
			log.Error("request failed",
				"err", err,
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"request_id", c.Response().Header().Get(echo.HeaderXRequestID))
		}

		_ = c.JSON(ae.Status, protocol.APIError{Code: ae.Code, Message: ae.Message, Fields: ae.Fields})
	}
}

func httpCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusMethodNotAllowed:
		return "method_not_allowed"
	case http.StatusRequestEntityTooLarge:
		return "payload_too_large"
	case http.StatusTooManyRequests:
		return "rate_limited"
	}
	return "http_error"
}
