// Package secrets keeps the refresh token in the operating system's keychain
// (Windows Credential Manager, macOS Keychain, or the Linux Secret Service).
package secrets

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const (
	service = "ClipSync"
	account = "refresh-tokens"
)

// Keyring stores one secret: the current refresh token.
type Keyring struct{}

// Load returns "" when nothing is stored
func (Keyring) Load() (string, error) {
	v, err := keyring.Get(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	return v, err
}

func (Keyring) Save(token string) error {
	return keyring.Set(service, account, token)
}

func (Keyring) Delete() error {
	err := keyring.Delete(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}
