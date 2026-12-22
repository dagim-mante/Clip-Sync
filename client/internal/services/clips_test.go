package services

import (
	"path/filepath"
	"strings"
	"testing"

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

func (f *fakeClipboard) SetText(s string) bool {
	if f.fail {
		return false
	}
	f.text = s
	return true
}

func newClips(t *testing.T) (*ClipService, *history.Store, *fakeClipboard, *int) {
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
	cs := NewClipService(session.New(cfg, noTokens{}, nil), h, cb, func() { hidden++ })
	return cs, h, cb, &hidden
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
	cs, h, _, _ := newClips(t)
	h.Upsert(protocol.Clip{ID: "1", Hash: "a", Seq: 1, Content: "x"})
	if r := cs.Delete("1"); !r.OK || len(h.List()) != 0 {
		t.Fatalf("Delete = %+v", r)
	}
	if r := cs.Delete("1"); r.OK {
		t.Error("deleting twice succeeded")
	}
}
