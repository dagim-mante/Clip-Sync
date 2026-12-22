package services

import (
	"context"
	"errors"
	"log"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

// DevicesAPI is the part of the server API the devices screen needs. *api.Client implements it.
type DevicesAPI interface {
	ListDevices(ctx context.Context, accessToken string) ([]protocol.Device, error)
}

// DevicesService lists the devices signed in to the current account.
type DevicesService struct {
	sess   *session.Session
	newAPI func(baseURL string) DevicesAPI
}

func NewDevicesService(sess *session.Session, newAPI func(baseURL string) DevicesAPI) *DevicesService {
	return &DevicesService{sess: sess, newAPI: newAPI}
}

// DevicesResult follows the same shape as AuthResult: expected failures are
// data with a stable Code and a Message fit to show.
type DevicesResult struct {
	OK      bool              `json:"ok"`
	Code    string            `json:"code,omitempty"`
	Message string            `json:"message,omitempty"`
	Devices []protocol.Device `json:"devices"`
}

// List returns the account's devices, the current one marked.
func (ds *DevicesService) List(ctx context.Context) DevicesResult {
	token, err := ds.sess.AccessToken(ctx)
	if err != nil {
		return devicesFailure(err)
	}
	devices, err := ds.newAPI(ds.sess.Status().ServerURL).ListDevices(ctx, token)
	if err != nil {
		return devicesFailure(err)
	}
	if devices == nil {
		devices = []protocol.Device{}
	}
	return DevicesResult{OK: true, Devices: devices}
}

func devicesFailure(err error) DevicesResult {
	resp := DevicesResult{Devices: []protocol.Device{}}
	var apiErr *api.Error

	switch {
	case errors.Is(err, session.ErrNotSignedIn):
		resp.Code = "not_signed_in"
		resp.Message = "You’re signed out. Sign in again."
	case api.IsAuthRejected(err):
		resp.Code = "session_expired"
		resp.Message = "Your session ended. Sign in again."
	case errors.As(err, &apiErr):
		resp.Code = apiErr.Code
		resp.Message = friendlyMessage(apiErr)
	case api.IsNetworkError(err):
		resp.Code = "network_error"
		resp.Message = "Can’t reach the server. Check your connection."
	default:
		log.Printf("devices: unexpected error: %v", err)
		resp.Code = "internal_error"
		resp.Message = "Something went wrong. Try again."
	}
	return resp
}
