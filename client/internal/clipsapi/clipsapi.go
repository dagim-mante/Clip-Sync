// Package clipsapi calls the server's clip routes on behalf of the signed-in
// user. It gets tokens from the session and applies the 401 rules: an expired
// access token is refreshed and the request retried once; a rejected token or
// refresh ends the session.
package clipsapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

// ErrSessionEnded means the server no longer accepts this session. The
// session has been invalidated; stop syncing until the next sign-in.
var ErrSessionEnded = errors.New("clipsapi: the session has ended")

// Doer sends one authorized request. *api.Client implements it.
type Doer interface {
	Do(ctx context.Context, method, path, token string, in, out any) error
}

// Tokens is the part of the session clipsapi needs. *session.Session implements it.
type Tokens interface {
	AccessToken(ctx context.Context) (string, error)
	ForceRefresh(ctx context.Context) error
	Invalidate()
}

type Client struct {
	http   Doer
	tokens Tokens
}

func New(http Doer, tokens Tokens) *Client {
	return &Client{http: http, tokens: tokens}
}

// Push uploads text from this device. The server dedupes by content, so
// pushing the same text again is safe: it only moves the clip to the top.
func (c *Client) Push(ctx context.Context, content string) (*protocol.Clip, error) {
	var out protocol.Clip
	req := protocol.CreateClipReq{Kind: "text", Content: content}
	if err := c.call(ctx, http.MethodPost, "/v1/clips/", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// History returns the latest live clips and the cursor to sync from.
func (c *Client) History(ctx context.Context) (*protocol.HistoryResp, error) {
	var out protocol.HistoryResp
	if err := c.call(ctx, http.MethodGet, "/v1/clips/", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Sync returns changes (tombstones included) with seq > after, oldest first.
func (c *Client) Sync(ctx context.Context, after int64, limit int) (*protocol.SyncResp, error) {
	var out protocol.SyncResp
	path := fmt.Sprintf("/v1/clips/sync?after=%d&limit=%d", after, limit)
	if err := c.call(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a clip on every device.
func (c *Client) Delete(ctx context.Context, id string) error {
	return c.call(ctx, http.MethodDelete, "/v1/clips/"+url.PathEscape(id), nil, nil)
}

func (c *Client) call(ctx context.Context, method, path string, in, out any) error {
	token, err := c.tokens.AccessToken(ctx)
	if err != nil {
		return c.tokenErr(err)
	}
	err = c.http.Do(ctx, method, path, token, in, out)
	if code, ok := unauthorized(err); ok {
		if code != "token_expired" {
			c.tokens.Invalidate() // device_revoked, invalid_token, ...
			return ErrSessionEnded
		}
		if err := c.tokens.ForceRefresh(ctx); err != nil {
			return c.tokenErr(err)
		}
		if token, err = c.tokens.AccessToken(ctx); err != nil {
			return c.tokenErr(err)
		}
		err = c.http.Do(ctx, method, path, token, in, out)
		if _, ok := unauthorized(err); ok {
			c.tokens.Invalidate() // a fresh token was refused too
			return ErrSessionEnded
		}
	}
	return err
}

// tokenErr maps a failure to get a token: the session saying "signed out" or
// the server rejecting the refresh both end the session (refreshNow has
// already signed out locally for a rejection); anything else (network) is
// passed on so the caller can retry later.
func (c *Client) tokenErr(err error) error {
	if errors.Is(err, session.ErrNotSignedIn) || api.IsAuthRejected(err) {
		c.tokens.Invalidate()
		return ErrSessionEnded
	}
	return err
}

func unauthorized(err error) (code string, ok bool) {
	var e *api.Error
	if errors.As(err, &e) && (e.Status == http.StatusUnauthorized || e.Status == http.StatusForbidden) {
		return e.Code, true
	}
	return "", false
}

// IsClientError reports a 4xx answer other than 401/403: the request itself
// is wrong (too large, invalid) and retrying won't help.
func IsClientError(err error) bool {
	var e *api.Error
	return errors.As(err, &e) && e.Status >= 400 && e.Status < 500 &&
		e.Status != http.StatusUnauthorized && e.Status != http.StatusForbidden &&
		e.Status != http.StatusTooManyRequests && e.Status != http.StatusRequestTimeout
}

// IsNotFound reports a 404 (unknown clip, or someone else's).
func IsNotFound(err error) bool {
	var e *api.Error
	return errors.As(err, &e) && e.Status == http.StatusNotFound
}
