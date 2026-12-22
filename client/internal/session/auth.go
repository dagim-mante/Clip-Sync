package session

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/platform"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

const serverSignOutTimeout = 3 * time.Second

// Login signs in with an existing account.
func (s *Session) Login(ctx context.Context, email, password string) error {
	if err := s.prepare(); err != nil {
		return err
	}
	resp, err := s.api.Login(ctx, protocol.LoginReq{
		Email:      strings.TrimSpace(email),
		Password:   password,
		DeviceName: platform.DeviceName(),
		Platform:   platform.Name(),
		DeviceID:   s.cfg.Get().DeviceID, // reuse this install's device if the server still knows it
	})
	if err != nil {
		return err
	}
	s.applyAuth(resp)
	return nil
}

// Register creates an account and signs in with it.
func (s *Session) Register(ctx context.Context, name, email, password string) error {
	if err := s.prepare(); err != nil {
		return err
	}
	resp, err := s.api.Register(ctx, protocol.RegisterReq{
		Name:       strings.TrimSpace(name),
		Email:      strings.TrimSpace(email),
		Password:   password,
		DeviceName: platform.DeviceName(),
		Platform:   platform.Name(),
	})
	if err != nil {
		return err
	}
	s.applyAuth(resp)
	return nil
}

// Logout ends the session. It always succeeds locally; revoking the token on
// the server is best effort (the server may be unreachable).
func (s *Session) Logout(ctx context.Context) {
	s.mu.Lock()
	token, state := s.refresh, s.state
	s.mu.Unlock()

	// Local sign-out first: the UI flips immediately and the keychain is cleared
	// even if the server never answers.
	s.signOutLocal("")

	if token == "" || state == StateOffline {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, serverSignOutTimeout)
	defer cancel()
	if err := s.api.Logout(ctx, token); err != nil {
		log.Printf("session: the server could not revoke the token (signed out locally): %v", err)
	}
}

// prepare checks that the session may sign in: only a signed-out one may.
func (s *Session) prepare() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != StateLoggedOut {
		return ErrAlreadySignedIn
	}
	return nil
}
