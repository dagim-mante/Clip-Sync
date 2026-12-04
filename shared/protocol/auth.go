package protocol

import "time"

type RegisterReq struct {
	Name       string `json:"name" validate:"required,max=100"`
	Email      string `json:"email" validate:"required,email,max=254"`
	Password   string `json:"password" validate:"required,min=10,max=128"`
	DeviceName string `json:"deviceName" validate:"max=100"`
	Platform   string `json:"platform"   validate:"omitempty,oneof=windows macos linux"`
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type AuthResp struct {
	User            User      `json:"user"`
	DeviceID        string    `json:"deviceId"`
	AccessToken     string    `json:"accessToken"`
	AccessExpiresAt time.Time `json:"accessExpiresAt"`
	RefreshToken    string    `json:"refreshToken"`
}

type LoginReq struct {
	Email      string `json:"email"      validate:"required,email,max=254"`
	Password   string `json:"password"   validate:"required,max=128"` // no min: don't lock out users if the policy changes
	DeviceName string `json:"deviceName" validate:"max=100"`
	Platform   string `json:"platform"   validate:"omitempty,oneof=windows macos linux"`
	DeviceID   string `json:"deviceId"   validate:"omitempty,uuid"`
}

type RefreshReq struct {
	RefreshToken string `json:"refresh_token" validate:"required,max=200"`
}

type LogOutReq struct {
	RefreshToken string `json:"refresh_token" validate:"required,max=200"`
}

type MeResp struct {
	User     User   `json:"user"`
	DeviceID string `json:"deviceId"`
}
