package session

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/config"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

const maxRetryDelay = 30 * time.Second

// Start restores the session stored by a previous run and then keeps the
// access token fresh, all in the background, until ctx ends.
// Until the restore finishes the state is StateRestoring.
func (s *Session) Start(ctx context.Context) {
	go s.run(ctx)
}

func (s *Session) run(ctx context.Context) {
	token, err := s.tokens.Load()
	if err != nil {
		log.Printf("session: reading the stored token: %v", err)
	}
	if token == "" {
		s.SetState(StateLoggedOut, nil)
	} else {
		s.mu.Lock()
		s.refresh = token
		s.mu.Unlock()
		s.refreshUntilSettled(ctx)
	}
	s.refreshLoop(ctx)
}

// refreshLoop refreshes the access token shortly before it expires, for as
// long as the user is signed in. A sign-in, sign-out or manual refresh wakes
// it (replan) so it always waits on the current token's expiry.
func (s *Session) refreshLoop(ctx context.Context) {
	for {
		s.mu.Lock()
		state, exp := s.state, s.accessExp
		s.mu.Unlock()

		var due <-chan time.Time
		var timer *time.Timer
		if state == StateLoggedIn {
			timer = time.NewTimer(time.Until(exp) - refreshMargin) // fires at once if already due
			due = timer.C
		}

		select {
		case <-ctx.Done():
			stopTimer(timer)
			return
		case <-s.kick:
			stopTimer(timer)
		case <-due:
			s.refreshUntilSettled(ctx)
		}
	}
}

func stopTimer(t *time.Timer) {
	if t != nil {
		t.Stop()
	}
}

// refreshUntilSettled refreshes the token until the outcome is final: new
// tokens, or the server rejecting the session (which signs out, see
// refreshNow). Transient failures (server unreachable or erroring) keep the
// session, mark it offline and retry with a growing delay.
func (s *Session) refreshUntilSettled(ctx context.Context) {
	delay := time.Second
	for {
		err := s.refreshNow(ctx)
		switch {
		case err == nil, ctx.Err() != nil:
			return
		case errors.Is(err, ErrNotSignedIn), api.IsAuthRejected(err):
			return // refreshNow already signed out locally
		}

		log.Printf("session: could not refresh the session yet: %v", err)
		s.goOffline()
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
			delay = time.Second
		case <-time.After(delay):
			delay = min(delay*2, maxRetryDelay)
		}
	}
}

// Retry asks the offline loop to try again right now. It never blocks.
func (s *Session) Retry() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Session) goOffline() {
	var user *protocol.User
	if c := s.cfg.Get(); c.Email != "" {
		user = &protocol.User{Email: c.Email, Name: c.Name}
	}
	s.SetState(StateOffline, user)
}

// AccessToken returns a token that is valid for at least a few more seconds,
// refreshing it first when needed. Everything that calls the server on the
// user's behalf (clips, devices) gets its token from here.
//
// Errors: ErrNotSignedIn, an *api.Error whose IsAuthRejected is true (the
// session ended and the user was signed out), or a network error (stay signed in, try later).
func (s *Session) AccessToken(ctx context.Context) (string, error) {
	s.mu.Lock()
	tok, exp := s.accessToken, s.accessExp
	s.mu.Unlock()
	if tok != "" && time.Until(exp) > refreshMargin {
		return tok, nil
	}

	if err := s.refreshNow(ctx); err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.accessToken, nil
}

// ForceRefresh gets a new access token now, even if the current one looks
// valid (the server said it expired: clock skew). Errors as AccessToken.
func (s *Session) ForceRefresh(ctx context.Context) error {
	return s.refreshNow(ctx)
}

// Invalidate ends the session locally because the server no longer accepts
// it (device revoked, token rejected). The UI is told the session expired.
func (s *Session) Invalidate() {
	s.mu.Lock()
	state := s.state
	s.mu.Unlock()
	if state == StateLoggedOut {
		return
	}
	s.signOutLocal(ReasonSessionExpired)
}

// refreshNow trades the refresh token for a new pair. Concurrent callers share
// one request. That matters: the server treats a refresh token used twice as
// stolen and ends the whole session.
func (s *Session) refreshNow(ctx context.Context) error {
	_, err, _ := s.sf.Do("refresh", func() (any, error) {
		s.mu.Lock()
		token := s.refresh
		s.mu.Unlock()
		if token == "" {
			return nil, ErrNotSignedIn
		}

		resp, err := s.api.Refresh(ctx, token)
		if err != nil {
			if api.IsAuthRejected(err) {
				s.signOutIfCurrent(token) // the server says this session is over
			}
			return nil, err
		}
		s.applyAuth(resp)
		return nil, nil
	})
	return err
}

// applyAuth stores a fresh set of credentials and marks the session signed in.
func (s *Session) applyAuth(resp *protocol.AuthResp) {
	// Save the new refresh token before using it. The server already revoked the
	// previous one, so losing the new one would force a sign-in on next start.
	if err := s.tokens.Save(resp.RefreshToken); err != nil {
		log.Printf("session: could not save the token to the system keychain: %v", err)
		// Don't leave the old (now revoked) token behind: replaying it next start
		// would look like theft to the server. The session lasts until the app closes.
		if err := s.tokens.Delete(); err != nil {
			log.Printf("session: could not clear the stale token: %v", err)
		}
	}
	err := s.cfg.Update(func(c *config.Settings) {
		c.DeviceID = resp.DeviceID
		c.Email = resp.User.Email
		c.Name = resp.User.Name
	})
	if err != nil {
		log.Printf("session: saving settings: %v", err)
	}

	user := resp.User
	s.mu.Lock()
	s.refresh = resp.RefreshToken
	s.accessToken = resp.AccessToken
	s.accessExp = resp.AccessExpiresAt
	changed := s.state != StateLoggedIn || !sameUser(s.user, &user)
	s.state, s.user, s.reason = StateLoggedIn, &user, ""
	st, cb := s.statusLocked(), s.onChange
	s.mu.Unlock()

	s.replan() // new expiry: the refresh loop re-plans
	if changed && cb != nil {
		cb(st)
	}
}

// signOutLocal forgets the session on this computer. The device id and the
// last email stay, so signing back in is quick and reuses the same device entry.
// reason is empty for a sign-out the user asked for.
func (s *Session) signOutLocal(reason string) {
	if err := s.tokens.Delete(); err != nil {
		log.Printf("session: could not clear the stored token: %v", err)
	}
	if err := s.cfg.Update(func(c *config.Settings) { c.Name = "" }); err != nil {
		log.Printf("session: saving settings: %v", err)
	}
	s.mu.Lock()
	s.refresh, s.accessToken, s.accessExp = "", "", time.Time{}
	s.reason = reason
	s.mu.Unlock()
	s.SetState(StateLoggedOut, nil)
}

// signOutIfCurrent signs out only if token is still the active refresh token,
// so a refresh that failed late can't sign out a newer login.
func (s *Session) signOutIfCurrent(token string) {
	s.mu.Lock()
	current := s.refresh == token
	s.mu.Unlock()
	if current {
		s.signOutLocal(ReasonSessionExpired)
	}
}
