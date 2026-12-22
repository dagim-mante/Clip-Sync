package api

import (
	"context"
	"net/http"
	"net/url"

	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

// ListDevices returns every device signed in to the account.
func (c *Client) ListDevices(ctx context.Context, accessToken string) ([]protocol.Device, error) {
	var resp []protocol.Device
	if err := c.doAuth(ctx, http.MethodGet, "/v1/devices/", accessToken, nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// RevokeDevice signs a device out of the account and revokes its refresh token.
func (c *Client) RevokeDevice(ctx context.Context, accessToken, id string) error {
	return c.doAuth(ctx, http.MethodDelete, "/v1/devices/"+url.PathEscape(id), accessToken, nil, nil)
}

// UpdateDevice renames a device and sets its platform. The server stores
// "unknown" when the platform is empty, so callers should send the current one.
func (c *Client) UpdateDevice(ctx context.Context, accessToken, id string, req protocol.UpdateDeviceReq) (*protocol.UpdateDeviceResp, error) {
	var resp protocol.UpdateDeviceResp
	if err := c.doAuth(ctx, http.MethodPut, "/v1/devices/"+url.PathEscape(id), accessToken, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
