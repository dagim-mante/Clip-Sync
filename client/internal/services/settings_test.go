package services

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dagim-mante/Clip-Sync/client/internal/config"
)

type fakeBinder struct {
	taken      map[string]bool // accelerators another app owns
	registered map[string]bool
}

func newBinder(taken ...string) *fakeBinder {
	b := &fakeBinder{taken: map[string]bool{}, registered: map[string]bool{}}
	for _, t := range taken {
		b.taken[strings.ToLower(t)] = true
	}
	return b
}

func (b *fakeBinder) Register(a string, _ func()) error {
	k := strings.ToLower(a)
	if b.taken[k] || b.registered[k] {
		return errors.New("already registered")
	}
	b.registered[k] = true
	return nil
}

func (b *fakeBinder) Unregister(a string) error {
	delete(b.registered, strings.ToLower(a))
	return nil
}

type fakeSync struct{ paused, apply bool }

func (f *fakeSync) SetPaused(p bool)      { f.paused = p }
func (f *fakeSync) SetApplyRemote(o bool) { f.apply = o }

func newSettings(t *testing.T, b *fakeBinder) (*SettingsService, *config.Store, *Hotkeys, *fakeSync) {
	t.Helper()
	cfg, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	hk := NewHotkeys(b, func() {})
	eng := &fakeSync{}
	return NewSettingsService(cfg, hk, eng, nil), cfg, hk, eng
}

func TestHotkeyChangeAndRollback(t *testing.T) {
	b := newBinder("Alt+Space")
	ss, cfg, hk, _ := newSettings(t, b)
	if err := hk.Bind(DefaultHotkey); err != nil {
		t.Fatal(err)
	}

	r := ss.SetHotkey("CmdOrCtrl+Alt+C")
	if !r.OK || r.Settings.Hotkey != "CmdOrCtrl+Alt+C" || cfg.Get().Hotkey != "CmdOrCtrl+Alt+C" {
		t.Fatalf("change = %+v, saved %q", r, cfg.Get().Hotkey)
	}
	if b.registered[strings.ToLower(DefaultHotkey)] {
		t.Error("old shortcut still registered")
	}

	// Taken by another app: the previous shortcut stays active and saved.
	r = ss.SetHotkey("Alt+Space")
	if r.OK || r.Settings.Hotkey != "CmdOrCtrl+Alt+C" || r.Settings.HotkeyError != "" ||
		!b.registered["cmdorctrl+alt+c"] || cfg.Get().Hotkey != "CmdOrCtrl+Alt+C" {
		t.Fatalf("rollback = %+v registered=%v", r, b.registered)
	}

	// Back to the default is stored as "use the default".
	if r := ss.SetHotkey(DefaultHotkey); !r.OK || cfg.Get().Hotkey != "" {
		t.Fatalf("reset = %+v, saved %q", r, cfg.Get().Hotkey)
	}
}

func TestStartupHotkeyFailureIsReported(t *testing.T) {
	b := newBinder(DefaultHotkey)
	ss, _, hk, _ := newSettings(t, b)
	if err := hk.Bind(DefaultHotkey); err == nil {
		t.Fatal("Bind succeeded on a taken shortcut")
	}
	v := ss.Get()
	if v.Hotkey != DefaultHotkey || v.HotkeyError == "" {
		t.Fatalf("view = %+v", v)
	}
	// Choosing a free one clears the error.
	if r := ss.SetHotkey("CmdOrCtrl+Alt+V"); !r.OK || r.Settings.HotkeyError != "" {
		t.Fatalf("after change = %+v", r)
	}
}

func TestSyncTogglesApplyAndPersist(t *testing.T) {
	ss, cfg, _, eng := newSettings(t, newBinder())
	ss.SetPaused(true)
	ss.SetApplyRemote(true)
	if !eng.paused || !eng.apply || !cfg.Get().Paused || !cfg.Get().ApplyRemote {
		t.Fatalf("engine %+v, saved %+v", eng, cfg.Get())
	}
	v := ss.Get()
	if !v.Paused || !v.ApplyRemote || v.DefaultHotkey != DefaultHotkey {
		t.Fatalf("view = %+v", v)
	}
}
