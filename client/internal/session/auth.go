package session

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/config"
	"github.com/dagim-mante/Clip-Sync/client/internal/platform"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

const serverSignOutTimeout = 3 * time.Second

// Login signs in with an existing account. serverURL may be empty to use the saved one.
func (s *Session) Login(ctx context.Context, serverURL, email, password string) error {
	client, base, err := s.prepare(serverURL)
	if err != nil {
		return err
	}

	resp, err := client.Login(ctx, protocol.LoginReq{
		Email:      strings.TrimSpace(email),
		Password:   password,
		DeviceName: platform.DeviceName(),
		Platform:   platform.Name(),
		DeviceID:   s.cfg.Get().DeviceID, // reuse this install's device if the server still knows it
	})

	if err != nil {
		return err
	}
	s.adopt(client, base, resp)
	return nil
}

// Register creates an account and signs in with it.
func (s *Session) Register(ctx context.Context, serverURL, name, email, password string) error {
	client, base, err := s.prepare(serverURL)
	if err != nil {
		return err
	}
	resp, err := client.Register(ctx, protocol.RegisterReq{
		Name:       strings.TrimSpace(name),
		Email:      strings.TrimSpace(email),
		Password:   password,
		DeviceName: platform.DeviceName(),
		Platform:   platform.Name(),
	})
	if err != nil {
		return err
	}
	s.adopt(client, base, resp)
	return nil
}

// Logout ends the session. It always succeeds locally; revoking the token on
// the server is best effort (the server may be unreachable).
func (s *Session) Logout(ctx context.Context) {
	s.mu.Lock()
	token, client, state := s.refresh, s.api, s.state
	s.mu.Unlock()

	// Local sign-out first: the UI flips immediately and the keychain is cleared
	// even if the server never answers.
	s.signOutLocal()

	if token == "" || state == StateOffline {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, serverSignOutTimeout)
	defer cancel()
	if err := client.Logout(ctx, token); err != nil {
		log.Printf("session: the server could not revoke the token (signed out locally): %v", err)
	}
}

// prepare validates the server address and builds a client for it.
// Only a signed-out session may sign in.
func (s *Session) prepare(serverURL string) (AuthAPI, string, error) {
	s.mu.Lock()
	state := s.state
	s.mu.Unlock()
	if state != StateLoggedOut {
		return nil, "", ErrAlreadySignedIn
	}

	if strings.TrimSpace(serverURL) == "" {
		serverURL = s.cfg.Get().ServerURL
	}

	base, err := NormalizeServerURL(serverURL)
	if err != nil {
		return nil, "", err
	}
	return s.newAPI(base), base, nil
}

func (s *Session) adopt(client AuthAPI, base string, resp *protocol.AuthResp) {
	if err := s.cfg.Update(func(c *config.Settings) { c.ServerURL = base }); err != nil {
		log.Printf("session: saving the server address: %v", err)
	}
	s.mu.Lock()
	s.api = client
	s.mu.Unlock()
	s.applyAuth(resp)
}
