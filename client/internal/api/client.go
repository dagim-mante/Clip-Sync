package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

const (
	requestTimeout   = 15 * time.Second
	maxResponseBytes = 1 << 20
)

type Client struct {
	base string
	http *http.Client
}

// New creates a client for a server address like "https://clips.example.com"
func New(base string) *Client {
	return &Client{
		base: strings.TrimRight(base, "/"),
		http: &http.Client{Timeout: requestTimeout},
	}
}

// Error is a non-2xx answer from the server.
type Error struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s (HTTP %d): %s", e.Code, e.Status, e.Message)
}

// NetworkError means the request never got a usable answer: no connection,
// DNS failure, TLS failure, timeout, or the context was cancelled.
type NetworkError struct{ Err error }

func (e *NetworkError) Error() string { return "network: " + e.Err.Error() }
func (e *NetworkError) Unwrap() error { return e.Err }

// checks if error is a network error
func IsNetworkError(err error) bool {
	var newErr *NetworkError
	return errors.As(err, &newErr)
}

// checks if an error is an auth error(unauthorized or forbidden) used for refresh token
func IsAuthRejected(err error) bool {
	var newErr *Error
	return errors.As(err, &newErr) && (newErr.Status == http.StatusUnauthorized || newErr.Status == http.StatusForbidden)
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	return c.doAuth(ctx, method, path, "", in, out)
}

// Do sends an authorized JSON request for other API packages (clipsapi):
// in is encoded as the body when non-nil, out receives a 2xx body when
// non-nil. Failures are *Error (the server answered) or *NetworkError.
func (c *Client) Do(ctx context.Context, method, path, token string, in, out any) error {
	return c.doAuth(ctx, method, path, token, in, out)
}

// doAuth is do with an "Authorization: Bearer <token>" header; an empty token sends none.
func (c *Client) doAuth(ctx context.Context, method, path, token string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		body = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return &NetworkError{Err: err}
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return &NetworkError{Err: err}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out == nil || len(data) == 0 {
			return nil
		}
		if err := json.Unmarshal(data, out); err != nil {
			// a 2XX code response with unmarshal error is probably pointing at wrong web server
			return &Error{Status: resp.StatusCode, Code: "bad_response", Message: "unexpected response from the server"}
		}
		return nil
	}
	return decodeError(resp.StatusCode, data)
}

func decodeError(statusCode int, data []byte) error {
	var apiErr protocol.APIError
	if err := json.Unmarshal(data, &apiErr); err == nil && apiErr.Code != "" {
		return &Error{Code: apiErr.Code, Status: statusCode, Message: apiErr.Message, Fields: apiErr.Fields}
	}
	// not our server's error format (a proxy's error page, a wrong address, ...)
	return &Error{Status: statusCode, Code: "http_error", Message: http.StatusText(statusCode)}
}
