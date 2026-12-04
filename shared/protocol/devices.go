package protocol

import (
	"time"
)

type Device struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	Name       string     `json:"name"`
	Platform   string     `json:"platform"`
	CreatedAt  time.Time  `json:"created_at"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	Current    bool       `json:"current"`
}

type UpdateDeviceReq struct {
	DeviceName string `json:"deviceName" validate:"required,max=100"`
	Platform   string `json:"platform" validate:"omitempty,oneof=windows macos linux"`
}

type UpdateDeviceResp struct {
	ID         string `json:"id"`
	DeviceName string `json:"deviceName"`
	Platform   string `json:"platform"`
}
