// Package session owns "who is signed in": the tokens, the sign-in/sign-out
// flows, restoring the session at startup, and keeping the access token fresh.
package session

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/config"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
	"golang.org/x/sync/singleflight"
)

type State string

const (
	// StateRestoring: the app just started and is checking the stored session.
	StateRestoring State = "restoring"
	// StateLoggedOut: no session. Show the sign-in screen.
	StateLoggedOut State = "logged_out"
	// StateLoggedIn: signed in with a working session.
	StateLoggedIn State = "logged_in"
	// StateOffline: a session is stored but the server can't be reached right
	// now. The app keeps retrying in the background.
	StateOffline State = "offline"
)

// Reasons a session ended without the user asking (Status.Reason).
const ReasonSessionExpired = "session_expired"

// Status is what the UI needs to know. It is sent to the frontend as JSON.
type Status struct {
	State     State          `json:"state"`
	User      *protocol.User `json:"user"`
	LastEmail string         `json:"lastEmail"`
	// Reason says why the session last ended when it wasn't the user's choice;
	// empty otherwise. Cleared on the next sign-in.
	Reason string `json:"reason,omitempty"`
}

// AuthAPI is the part of the server API the session needs. *api.Client implements it.
type AuthAPI interface {
	Register(ctx context.Context, req protocol.RegisterReq) (*protocol.AuthResp, error)
	Login(ctx context.Context, req protocol.LoginReq) (*protocol.AuthResp, error)
	Refresh(ctx context.Context, refreshToken string) (*protocol.AuthResp, error)
	Logout(ctx context.Context, refreshToken string) error
}

// TokenStore keeps the refresh token somewhere safe between runs.
// Load returns "" with no error when nothing is stored. secrets.Keychain implements it
type TokenStore interface {
	Load() (string, error)
	Save(token string) error
	Delete() error
}

var (
	ErrNotSignedIn     = errors.New("session: not signed in")
	ErrAlreadySignedIn = errors.New("session: already signed in")
)

// refreshMargin: an access token with less than this left is refreshed before use.
const refreshMargin = 30 * time.Second

type Session struct {
	cfg    *config.Store
	tokens TokenStore
	api    AuthAPI

	sf   singleflight.Group //make concurrent refresh requests share one request
	wake chan struct{}      // retry now signal on offline loop
	kick chan struct{}      // tokens or state changed: the refresh loop re-plans

	mu          sync.Mutex // guards everything below
	state       State
	reason      string
	user        *protocol.User
	refresh     string
	accessToken string
	accessExp   time.Time
	onChange    func(Status)
}

func New(cfg *config.Store, tokens TokenStore, api AuthAPI) *Session {
	return &Session{
		cfg:    cfg,
		tokens: tokens,
		api:    api,
		wake:   make(chan struct{}),
		kick:   make(chan struct{}, 1),
		state:  StateRestoring,
	}
}

func (s *Session) OnChange(fn func(Status)) {
	s.mu.Lock()
	s.onChange = fn
	s.mu.Unlock()
}

func (s *Session) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.statusLocked()
}

// DeviceID is this installation's id on the server ("" before the first sign-in).
func (s *Session) DeviceID() string {
	return s.cfg.Get().DeviceID
}

func (s *Session) statusLocked() Status {
	c := s.cfg.Get()
	st := Status{State: s.state, LastEmail: c.Email, Reason: s.reason}
	if s.user != nil {
		u := *s.user
		st.User = &u
	}
	return st
}

func (s *Session) SetState(next State, user *protocol.User) {
	s.mu.Lock()
	changed := s.state != next || !sameUser(s.user, user)
	s.state, s.user = next, user
	st, cb := s.statusLocked(), s.onChange
	s.mu.Unlock()

	s.replan()
	if changed && cb != nil {
		cb(st)
	}
}

// replan wakes the refresh loop so it recomputes when to refresh. Never blocks.
func (s *Session) replan() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

func sameUser(a, b *protocol.User) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
