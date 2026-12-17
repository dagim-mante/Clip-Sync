package api

import (
	"context"
	"net/http"

	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

func (c *Client) Register(ctx context.Context, req protocol.RegisterReq) (*protocol.AuthResp, error) {
	var resp protocol.AuthResp
	if err := c.do(ctx, http.MethodPost, "/v1/auth/register", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) Login(ctx context.Context, req protocol.LoginReq) (*protocol.AuthResp, error) {
	var resp protocol.AuthResp
	if err := c.do(ctx, http.MethodPost, "/v1/auth/login", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Refresh trades a refresh token for a new access token AND a new refresh
// token. The old refresh token is dead afterwards: the caller must store the new one.
func (c *Client) Refresh(ctx context.Context, refreshToken string) (*protocol.AuthResp, error) {
	var resp protocol.AuthResp
	req := protocol.RefreshReq{RefreshToken: refreshToken}
	if err := c.do(ctx, http.MethodPost, "/v1/auth/refresh", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) Logout(ctx context.Context, refreshToken string) error {
	req := protocol.LogOutReq{RefreshToken: refreshToken}
	return c.do(ctx, http.MethodPost, "/v1/auth/logout", req, nil)
}
