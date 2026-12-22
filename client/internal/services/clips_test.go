package services

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"

	"github.com/dagim-mante/Clip-Sync/client/internal/config"
	"github.com/dagim-mante/Clip-Sync/client/internal/history"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

type noTokens struct{}

func (noTokens) Load() (string, error) { return "", nil }
func (noTokens) Save(string) error     { return nil }
func (noTokens) Delete() error         { return nil }

type fakeClipboard struct {
	text string
	fail bool
}

func (f *fakeClipboard) WriteClipboard(s string) bool {
	if f.fail {
		return false
	}
	f.text = s
	return true
}

type fakeDeleter struct{ err error }

func (f *fakeDeleter) Delete(context.Context, string) error { return f.err }

type fakeDevices struct {
	mu      sync.Mutex
	devices []protocol.Device
	calls   int
}

func (f *fakeDevices) ListDevices(context.Context, string) ([]protocol.Device, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.devices, nil
}
func (f *fakeDevices) RevokeDevice(context.Context, string, string) error { return nil }
func (f *fakeDevices) UpdateDevice(context.Context, string, string, protocol.UpdateDeviceReq) (*protocol.UpdateDeviceResp, error) {
	return &protocol.UpdateDeviceResp{}, nil
}

type staticToken struct{}

func (staticToken) AccessToken(context.Context) (string, error) { return "tok", nil }

func newClips(t *testing.T) (*ClipService, *history.Store, *fakeClipboard, *int) {
	cs, h, cb, hidden, _ := newClipsWith(t, &fakeDeleter{}, nil)
	return cs, h, cb, hidden
}

func newClipsWith(t *testing.T, del ClipDeleter, names *DeviceNames) (*ClipService, *history.Store, *fakeClipboard, *int, *ClipServiceDeps) {
	t.Helper()
	cfg, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Update(func(s *config.Settings) { s.DeviceID = "me" }); err != nil {
		t.Fatal(err)
	}
	h := history.New(10)
	cb := &fakeClipboard{}
	hidden := 0
	d := ClipServiceDeps{
		Session:     session.New(cfg, noTokens{}, nil),
		History:     h,
		Clipboard:   cb,
		HidePopup:   func() { hidden++ },
		Clips:       del,
		DeviceNames: names,
	}
	return NewClipService(d), h, cb, &hidden, &d
}

func TestListFiltersAndLabels(t *testing.T) {
	cs, h, _, _ := newClips(t)
	h.Upsert(
		protocol.Clip{ID: "1", Hash: "a", Seq: 1, DeviceID: "me", Content: "Hello World"},
		protocol.Clip{ID: "2", Hash: "b", Seq: 2, DeviceID: "other", Content: "goodbye"},
	)

	all := cs.List("")
	if all.Total != 2 || len(all.Clips) != 2 || all.Clips[0].ID != "2" {
		t.Fatalf("List(\"\") = %+v", all)
	}
	if !all.Clips[1].Mine || all.Clips[1].Device != "This device" || all.Clips[0].Mine {
		t.Errorf("device labels wrong: %+v", all.Clips)
	}

	got := cs.List("  WORLD ")
	if len(got.Clips) != 1 || got.Clips[0].ID != "1" || got.Total != 2 {
		t.Errorf("List(world) = %+v", got)
	}
}

func TestPreview(t *testing.T) {
	if got := preview("  a\n\n\tb  c \n"); got != "a b c" {
		t.Errorf("preview collapsed to %q", got)
	}
	long := strings.Repeat("x", previewRunes+50)
	if got := preview(long); len([]rune(got)) != previewRunes+1 || !strings.HasSuffix(got, "…") {
		t.Errorf("long preview has %d runes", len([]rune(got)))
	}
}

func TestUseWritesClipboardAndHides(t *testing.T) {
	cs, h, cb, hidden := newClips(t)
	h.Upsert(protocol.Clip{ID: "1", Hash: "a", Seq: 1, Content: "full text\nwith lines"})

	if r := cs.Use("1"); !r.OK || cb.text != "full text\nwith lines" || *hidden != 1 {
		t.Fatalf("Use = %+v, clipboard %q, hidden %d", r, cb.text, *hidden)
	}
	if r := cs.Use("missing"); r.OK || r.Code != "not_found" {
		t.Errorf("Use(missing) = %+v", r)
	}
	cb.fail = true
	if r := cs.Use("1"); r.OK || r.Code != "clipboard_error" || *hidden != 1 {
		t.Errorf("Use with failing clipboard = %+v, hidden %d", r, *hidden)
	}
}

func TestDelete(t *testing.T) {
	ctx := context.Background()
	del := &fakeDeleter{}
	cs, h, _, _, _ := newClipsWith(t, del, nil)
	h.Upsert(protocol.Clip{ID: "1", Hash: "a", Seq: 1, Content: "x"})

	del.err = &api.NetworkError{Err: errors.New("down")}
	if r := cs.Delete(ctx, "1"); r.OK || r.Code != "network_error" || len(h.List()) != 1 {
		t.Fatalf("offline Delete = %+v, kept %d", r, len(h.List()))
	}
	del.err = nil
	if r := cs.Delete(ctx, "1"); !r.OK || len(h.List()) != 0 {
		t.Fatalf("Delete = %+v", r)
	}
	if r := cs.Delete(ctx, "1"); r.OK {
		t.Error("deleting twice succeeded")
	}

	// Already gone on the server (deleted elsewhere): remove it here too.
	h.Upsert(protocol.Clip{ID: "2", Hash: "b", Seq: 2, Content: "y"})
	del.err = &api.Error{Status: http.StatusNotFound, Code: "not_found"}
	if r := cs.Delete(ctx, "2"); !r.OK || len(h.List()) != 0 {
		t.Fatalf("Delete of a server-side missing clip = %+v", r)
	}
}

func TestDeviceLabels(t *testing.T) {
	devs := &fakeDevices{devices: []protocol.Device{{ID: "laptop", Name: "Dagi's laptop"}}}
	var notified sync.WaitGroup
	notified.Add(1)
	var once sync.Once
	names := NewDeviceNames(staticToken{}, devs, func() { once.Do(notified.Done) })
	cs, h, _, _, _ := newClipsWith(t, &fakeDeleter{}, names)
	h.Upsert(
		protocol.Clip{ID: "1", Hash: "a", Seq: 1, DeviceID: "laptop", Content: "x"},
		protocol.Clip{ID: "2", Hash: "b", Seq: 2, DeviceID: "gone", Content: "y"},
		protocol.Clip{ID: "3", Hash: "c", Seq: 3, DeviceID: "me", Content: "z"},
	)

	// Before the names arrive: a neutral label, and a fetch is started.
	first := cs.List("")
	if first.Clips[1].Device != "Another device" || first.Clips[0].Device != "This device" {
		t.Fatalf("labels before names = %+v", first.Clips)
	}
	done := make(chan struct{})
	go func() { notified.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("names were never fetched")
	}

	got := cs.List("")
	if got.Clips[2].Device != "Dagi's laptop" || got.Clips[1].Device != "Removed device" || got.Clips[0].Device != "This device" {
		t.Fatalf("labels = %+v", got.Clips)
	}
	// "gone" is still unknown, but another fetch waits for the min gap.
	cs.List("")
	time.Sleep(20 * time.Millisecond)
	devs.mu.Lock()
	calls := devs.calls
	devs.mu.Unlock()
	if calls != 1 {
		t.Fatalf("device list fetched %d times", calls)
	}
}
