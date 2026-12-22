package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

func TestDeviceRequests(t *testing.T) {
	var got struct {
		method, path, auth string
		body               protocol.UpdateDeviceReq
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.method, got.path, got.auth = r.Method, r.URL.Path, r.Header.Get("Authorization")
		switch r.Method {
		case http.MethodDelete:
			if r.URL.Path == "/v1/devices/missing" {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(protocol.APIError{Code: "not_found", Message: "Not found"})
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case http.MethodPut:
			json.NewDecoder(r.Body).Decode(&got.body)
			w.WriteHeader(http.StatusAccepted)
			json.NewEncoder(w).Encode(protocol.UpdateDeviceResp{ID: "d1", DeviceName: got.body.DeviceName, Platform: got.body.Platform})
		}
	}))
	defer srv.Close()
	c := New(srv.URL)
	ctx := context.Background()

	if err := c.RevokeDevice(ctx, "tok", "d1"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if got.method != http.MethodDelete || got.path != "/v1/devices/d1" || got.auth != "Bearer tok" {
		t.Errorf("revoke sent %s %s auth=%q", got.method, got.path, got.auth)
	}

	err := c.RevokeDevice(ctx, "tok", "missing")
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Code != "not_found" || apiErr.Status != http.StatusNotFound {
		t.Errorf("revoke missing: %v", err)
	}

	resp, err := c.UpdateDevice(ctx, "tok", "d1", protocol.UpdateDeviceReq{DeviceName: "Laptop", Platform: "linux"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if got.method != http.MethodPut || got.path != "/v1/devices/d1" || got.body.DeviceName != "Laptop" || got.body.Platform != "linux" {
		t.Errorf("update sent %s %s %+v", got.method, got.path, got.body)
	}
	if resp.DeviceName != "Laptop" || resp.Platform != "linux" {
		t.Errorf("update decoded %+v", resp)
	}
}
