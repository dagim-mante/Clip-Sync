package services

import (
	"context"
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

const maxDeviceNameLen = 100

// DevicesAPI is the part of the server API the devices screen needs. *api.Client implements it.
type DevicesAPI interface {
	ListDevices(ctx context.Context, accessToken string) ([]protocol.Device, error)
	RevokeDevice(ctx context.Context, accessToken, id string) error
	UpdateDevice(ctx context.Context, accessToken, id string, req protocol.UpdateDeviceReq) (*protocol.UpdateDeviceResp, error)
}

// DevicesService manages the devices signed in to the current account.
type DevicesService struct {
	sess  *session.Session
	api   DevicesAPI
	names *DeviceNames // the popup's device labels; kept fresh from here
}

func NewDevicesService(sess *session.Session, api DevicesAPI, names *DeviceNames) *DevicesService {
	return &DevicesService{sess: sess, api: api, names: names}
}

// DevicesResult follows the same shape as AuthResult: expected failures are
// data with a stable Code and a Message fit to show.
type DevicesResult struct {
	OK      bool              `json:"ok"`
	Code    string            `json:"code,omitempty"`
	Message string            `json:"message,omitempty"`
	Devices []protocol.Device `json:"devices"`
}

// DeviceResult is the answer to Revoke and Update. Fields holds validation
// problems keyed by input field name ("name", "platform").
type DeviceResult struct {
	OK      bool              `json:"ok"`
	Code    string            `json:"code,omitempty"`
	Message string            `json:"message,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type UpdateDeviceInput struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform"` // "windows", "macos", "linux" or "" for unknown
}

// List returns the account's devices, the current one marked.
func (ds *DevicesService) List(ctx context.Context) DevicesResult {
	token, err := ds.sess.AccessToken(ctx)
	if err != nil {
		return listFailure(err)
	}
	devices, err := ds.api.ListDevices(ctx, token)
	if err != nil {
		return listFailure(err)
	}
	if devices == nil {
		devices = []protocol.Device{}
	}
	if ds.names != nil {
		ds.names.set(devices)
	}
	return DevicesResult{OK: true, Devices: devices}
}

// Revoke signs another device out of the account. This device can't revoke
// itself: that would end this session behind its back; sign out instead.
func (ds *DevicesService) Revoke(ctx context.Context, id string) DeviceResult {
	id = strings.TrimSpace(id)
	if id == "" {
		return DeviceResult{Code: "not_found", Message: notFoundMessage}
	}
	if id == ds.sess.DeviceID() {
		return DeviceResult{Code: "current_device", Message: "This is the device you’re using. Sign out instead."}
	}
	token, err := ds.sess.AccessToken(ctx)
	if err != nil {
		return actionFailure(err)
	}
	if err := ds.api.RevokeDevice(ctx, token, id); err != nil {
		return actionFailure(err)
	}
	ds.forgetNames()
	return DeviceResult{OK: true}
}

// Update renames a device and sets its platform.
func (ds *DevicesService) Update(ctx context.Context, in UpdateDeviceInput) DeviceResult {
	name := strings.TrimSpace(in.Name)
	switch {
	case name == "":
		return invalid("name", "Enter a name.")
	case utf8.RuneCountInString(name) > maxDeviceNameLen:
		return invalid("name", "Use 100 characters or fewer.")
	}
	switch in.Platform {
	case "", "windows", "macos", "linux":
	default:
		return invalid("platform", "Choose Windows, macOS or Linux.")
	}

	token, err := ds.sess.AccessToken(ctx)
	if err != nil {
		return actionFailure(err)
	}
	_, err = ds.api.UpdateDevice(ctx, token, in.ID, protocol.UpdateDeviceReq{DeviceName: name, Platform: in.Platform})
	if err != nil {
		return actionFailure(err)
	}
	ds.forgetNames()
	return DeviceResult{OK: true}
}

// forgetNames makes the popup reload device names after a rename or removal.
func (ds *DevicesService) forgetNames() {
	if ds.names != nil {
		ds.names.reset()
		if ds.names.notify != nil {
			ds.names.notify()
		}
	}
}

func invalid(field, msg string) DeviceResult {
	return DeviceResult{
		Code:    "validation_failed",
		Message: "Check the fields marked below.",
		Fields:  map[string]string{field: msg},
	}
}

const notFoundMessage = "This device was already removed. Refresh the list."

func listFailure(err error) DevicesResult {
	code, msg, _ := describe(err)
	return DevicesResult{Code: code, Message: msg, Devices: []protocol.Device{}}
}

func actionFailure(err error) DeviceResult {
	code, msg, fields := describe(err)
	return DeviceResult{Code: code, Message: msg, Fields: fields}
}

// describe turns an error from the session or the server into a stable code,
// a message fit to show, and field problems renamed to the input's names.
func describe(err error) (code, msg string, fields map[string]string) {
	var apiErr *api.Error
	switch {
	case errors.Is(err, session.ErrNotSignedIn):
		return "not_signed_in", "You’re signed out. Sign in again.", nil
	case api.IsAuthRejected(err):
		return "session_expired", "Your session ended. Sign in again.", nil
	case errors.As(err, &apiErr) && apiErr.Code == "not_found":
		return "not_found", notFoundMessage, nil
	case errors.As(err, &apiErr):
		if len(apiErr.Fields) > 0 {
			fields = map[string]string{}
			for k, v := range apiErr.Fields {
				if k == "deviceName" {
					k = "name"
				}
				fields[k] = v
			}
		}
		return apiErr.Code, friendlyMessage(apiErr), fields
	case api.IsNetworkError(err):
		return "network_error", "Can’t reach the server. Check your connection.", nil
	default:
		log.Printf("devices: unexpected error: %v", err)
		return "internal_error", "Something went wrong. Try again.", nil
	}
}
