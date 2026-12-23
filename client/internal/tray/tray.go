// Package tray builds the system tray icon and its menu and keeps them in
// step with the session and the sync engine. It is one of the few
// Wails-aware packages (with services and main); it holds no sync logic.
package tray

import (
	"context"
	_ "embed"
	"runtime"
	"sync"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/client/internal/syncer"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Placeholder icons generated for development. Replace these files with the
// real artwork (same names, PNG, about 64x64):
//   - tray-light.png: dark glyph, shown on light taskbars/menu bars
//   - tray-dark.png: light glyph, shown on dark taskbars/menu bars
//   - tray-template.png: black glyph with alpha, macOS template image
var (
	//go:embed icons/tray-light.png
	iconLight []byte
	//go:embed icons/tray-dark.png
	iconDark []byte
	//go:embed icons/tray-template.png
	iconTemplate []byte
)

// refreshEvery re-renders "Synced 3 min ago" while nothing else changes.
const refreshEvery = 30 * time.Second

// Actions are what the tray triggers. They are called on their own goroutine.
type Actions struct {
	ShowClipboard func()            // left click and "Show clipboard" (shows sign-in when signed out)
	OpenMain      func()            // "Open ClipSync…"
	SetPaused     func(paused bool) // "Pause sync" checkbox
	Quit          func()
}

type Tray struct {
	tray   *application.SystemTray
	status *application.MenuItem
	show   *application.MenuItem
	pause  *application.MenuItem

	mu       sync.Mutex
	started  bool // native menu calls are only possible once the app runs
	sess     session.State
	engine   syncer.Status
	paused   bool
	lastText string
}

// New creates the tray icon and menu. Call it before app.Run; Wails shows it
// when the application starts.
func New(app *application.App, act Actions) *Tray {
	t := &Tray{sess: session.StateRestoring, engine: syncer.Status{State: syncer.StateSignedOut}}

	menu := app.NewMenu()
	t.status = menu.Add("Starting…").SetEnabled(false)
	menu.AddSeparator()
	t.show = menu.Add("Show clipboard").OnClick(func(*application.Context) { act.ShowClipboard() })
	t.pause = menu.AddCheckbox("Pause sync", false).OnClick(func(ctx *application.Context) {
		// Wails has already toggled the box; ClickedMenuItem has the new value.
		act.SetPaused(ctx.ClickedMenuItem().Checked())
	})
	menu.Add("Open ClipSync…").OnClick(func(*application.Context) { act.OpenMain() })
	menu.AddSeparator()
	menu.Add("Quit ClipSync").OnClick(func(*application.Context) { act.Quit() })

	t.tray = app.SystemTray.New()
	setIcons(t.tray)
	t.tray.SetMenu(menu).OnClick(act.ShowClipboard)
	t.tray.SetTooltip("ClipSync")
	return t
}

// Started must be called once the application is running (ApplicationStarted):
// until then the tray only records state. It draws the current state and keeps
// "Synced N min ago" fresh until ctx ends.
func (t *Tray) Started(ctx context.Context) {
	t.mu.Lock()
	t.started = true
	t.mu.Unlock()
	t.render()
	go t.run(ctx)
}

// setIcons picks the icons per platform. They can't simply all be set: on
// Linux each setter replaces the one icon there is, so the last one (the
// black macOS template glyph) would win and vanish on a dark panel.
func setIcons(tray *application.SystemTray) {
	switch runtime.GOOS {
	case "darwin":
		tray.SetTemplateIcon(iconTemplate) // macOS tints it for the menu bar
	case "linux":
		// StatusNotifier hosts don't tell apps the panel colour. GNOME's
		// (Ubuntu's) top bar is always dark, as are most others: light glyph.
		tray.SetIcon(iconDark)
	default:
		tray.SetIcon(iconLight).SetDarkModeIcon(iconDark)
	}
}

// SetSession follows sign-in: the status line and "Show clipboard" / "Sign in…".
func (t *Tray) SetSession(st session.State) {
	t.mu.Lock()
	t.sess = st
	t.mu.Unlock()
	t.render()
}

// SetEngineStatus follows the sync engine.
func (t *Tray) SetEngineStatus(st syncer.Status) {
	t.mu.Lock()
	t.engine = st
	t.mu.Unlock()
	t.render()
}

// SetPaused ticks or unticks "Pause sync" (e.g. it changed in Settings).
func (t *Tray) SetPaused(p bool) {
	t.mu.Lock()
	t.paused = p
	t.mu.Unlock()
	t.render()
}

func (t *Tray) run(ctx context.Context) {
	tick := time.NewTicker(refreshEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			t.render()
		}
	}
}

func (t *Tray) render() {
	t.mu.Lock()
	if !t.started {
		t.mu.Unlock()
		return
	}
	text := statusText(t.sess, t.engine, time.Now())
	signedIn := t.sess != session.StateLoggedOut && t.sess != session.StateRestoring
	paused := t.paused
	changed := text != t.lastText
	t.lastText = text
	t.mu.Unlock()

	showLabel := "Show clipboard"
	if !signedIn {
		showLabel = "Sign in…"
	}
	// Native menu calls belong on the UI thread. Never wait for it here: the
	// callers may be holding up work the UI thread is waiting on (shutdown).
	application.InvokeAsync(func() {
		t.status.SetLabel(text)
		t.show.SetLabel(showLabel)
		t.pause.SetChecked(paused)
		t.pause.SetEnabled(signedIn)
		if changed {
			t.tray.SetTooltip("ClipSync: " + text) // runs inline on the UI thread
		}
	})
}
