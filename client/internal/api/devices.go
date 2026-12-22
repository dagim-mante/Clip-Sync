package api

import (
	"context"
	"net/http"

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
