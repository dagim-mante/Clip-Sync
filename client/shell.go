package main

import (
	"log"
	"sync"
	"sync/atomic"

	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// DefaultHotkey opens the clipboard popup from anywhere.
const DefaultHotkey = "CmdOrCtrl+Shift+V"

// shell owns the two windows, the global hotkey and the rules for showing
// them. The tray and the hotkey both go through showPopup.
type shell struct {
	app    *application.App
	sess   *session.Session
	engine syncNower
	main   *application.WebviewWindow
	popup *application.WebviewWindow

	quitting atomic.Bool // set on shutdown: windows may really close then

	mu        sync.Mutex
	hotkey    string
	hotkeyErr error // last registration failure, surfaced to settings later
}

// syncNower asks the sync engine for an immediate round. *syncer.Engine implements it.
type syncNower interface{ SyncNow() }

func newShell(app *application.App, sess *session.Session, engine syncNower) *shell {
	s := &shell{app: app, sess: sess, engine: engine}

	// The main window: sign-in and account screens. Closing it only hides it.
	s.main = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "ClipSync",
		Width:            1000,
		Height:           640,
		MinWidth:         760,
		MinHeight:        560,
		Hidden:           true,
		BackgroundColour: application.NewRGB(250, 250, 250),
		URL:              "/",
	})
	s.hideOnClose(s.main)

	// The popup: clipboard history, opened by the hotkey or a tray click.
	s.popup = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "popup",
		Title:            "ClipSync",
		Width:            420,
		Height:           520,
		Hidden:           true,
		Frameless:        true,
		AlwaysOnTop:      true,
		DisableResize:    true,
		HideOnFocusLost:  true,
		HideOnEscape:     true,
		BackgroundColour: application.NewRGB(250, 250, 250),
		URL:              "/#/popup",
		Windows:          application.WindowsWindow{HiddenOnTaskbar: true},
	})
	s.hideOnClose(s.popup)

	app.OnShutdown(func() { s.quitting.Store(true) })
	return s
}

// hideOnClose turns the close button into "hide": only Quit ends the app.
func (s *shell) hideOnClose(w *application.WebviewWindow) {
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if s.quitting.Load() {
			return // shutting down: let it close
		}
		e.Cancel()
		w.Hide()
	})
}

// showPopup opens the clipboard popup, or the main window when nobody is
// signed in (there is no history to show).
func (s *shell) showPopup() {
	switch s.sess.Status().State {
	case session.StateLoggedOut, session.StateRestoring:
		s.showMain()
		return
	}
	s.engine.SyncNow() // freshest history while the popup opens; never blocks
	s.popup.Center()
	s.popup.Show()
	s.popup.Focus()
	s.app.Event.Emit("popup:shown", nil)
}

// togglePopup is the hotkey: press once to open, again to close.
func (s *shell) togglePopup() {
	if s.popup.IsVisible() {
		s.popup.Hide()
		return
	}
	s.showPopup()
}

func (s *shell) hidePopup() { s.popup.Hide() }

func (s *shell) showMain() {
	s.main.Show()
	s.main.Focus()
}

// registerHotkey binds accel to the popup. It must run after the app has
// started: before that Wails only queues the binding and reports an OS
// rejection to its error handler instead of returning it. A failure is
// logged and kept for the settings screen; the app keeps running.
func (s *shell) registerHotkey(accel string) error {
	err := s.app.GlobalShortcut.Register(accel, s.togglePopup)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hotkeyErr = err
	if err != nil {
		log.Printf("shell: global hotkey %s is unavailable: %v", accel, err)
		return err
	}
	s.hotkey = accel
	return nil
}
