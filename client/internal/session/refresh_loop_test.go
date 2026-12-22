package session

import (
	"context"
	"net/http"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/config"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

type memTokens struct {
	mu  sync.Mutex
	tok string
}

func (m *memTokens) Load() (string, error) { m.mu.Lock(); defer m.mu.Unlock(); return m.tok, nil }
func (m *memTokens) Save(t string) error   { m.mu.Lock(); defer m.mu.Unlock(); m.tok = t; return nil }
func (m *memTokens) Delete() error         { return m.Save("") }

// fakeAPI hands out access tokens that expire after ttl; after rejectAfter
// successful refreshes it rejects the refresh token like a revoked session.
type fakeAPI struct {
	ttl         time.Duration
	rejectAfter int32
	refreshes   atomic.Int32
}

func (f *fakeAPI) resp() *protocol.AuthResp {
	return &protocol.AuthResp{
		User:            protocol.User{ID: "u1", Email: "a@b.c", Name: "A"},
		DeviceID:        "d1",
		AccessToken:     "access",
		AccessExpiresAt: time.Now().Add(f.ttl),
		RefreshToken:    "refresh",
	}
}
func (f *fakeAPI) Register(context.Context, protocol.RegisterReq) (*protocol.AuthResp, error) {
	return f.resp(), nil
}
func (f *fakeAPI) Login(context.Context, protocol.LoginReq) (*protocol.AuthResp, error) {
	return f.resp(), nil
}
func (f *fakeAPI) Refresh(context.Context, string) (*protocol.AuthResp, error) {
	if f.refreshes.Add(1) > f.rejectAfter {
		return nil, &api.Error{Status: http.StatusUnauthorized, Code: "invalid_token"}
	}
	return f.resp(), nil
}
func (f *fakeAPI) Logout(context.Context, string) error { return nil }

func newTestSession(t *testing.T, f *fakeAPI) *Session {
	t.Helper()
	cfg, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return New(cfg, &memTokens{}, f)
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestRefreshLoopRefreshesBeforeExpiryThenSignsOutOnRejection(t *testing.T) {
	// ttl below refreshMargin: every token is due at once, so the loop runs fast.
	f := &fakeAPI{ttl: refreshMargin - time.Second, rejectAfter: 3}
	s := newTestSession(t, f)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.Start(ctx)

	waitFor(t, "signed out at start", func() bool { return s.Status().State == StateLoggedOut })
	if err := s.Login(ctx, "a@b.c", "pw"); err != nil {
		t.Fatal(err)
	}

	waitFor(t, "sign-out after rejection", func() bool { return s.Status().State == StateLoggedOut })
	if got := f.refreshes.Load(); got != 4 {
		t.Errorf("refreshes = %d, want 4 (3 accepted, 1 rejected)", got)
	}
	if r := s.Status().Reason; r != ReasonSessionExpired {
		t.Errorf("reason = %q, want %q", r, ReasonSessionExpired)
	}
}

func TestRefreshLoopWaitsForExpiry(t *testing.T) {
	f := &fakeAPI{ttl: time.Hour, rejectAfter: 100}
	s := newTestSession(t, f)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.Start(ctx)

	waitFor(t, "signed out at start", func() bool { return s.Status().State == StateLoggedOut })
	if err := s.Login(ctx, "a@b.c", "pw"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if got := f.refreshes.Load(); got != 0 {
		t.Errorf("refreshed %d times for a token valid for an hour", got)
	}
	s.Logout(ctx)
	if st := s.Status(); st.State != StateLoggedOut || st.Reason != "" {
		t.Errorf("after logout: %+v", st)
	}
}
