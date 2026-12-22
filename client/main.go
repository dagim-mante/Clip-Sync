package main

import (
	"context"
	"embed"
	"log"
	"sync/atomic"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/clipsapi"
	"github.com/dagim-mante/Clip-Sync/client/internal/config"
	"github.com/dagim-mante/Clip-Sync/client/internal/history"
	"github.com/dagim-mante/Clip-Sync/client/internal/secrets"
	"github.com/dagim-mante/Clip-Sync/client/internal/services"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/client/internal/syncer"
	"github.com/dagim-mante/Clip-Sync/client/internal/tray"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

// Events sent to the frontend.
const (
	eventAuthChanged  = "auth:changed"  // payload: session.Status
	eventClipsUpdated = "clips:updated" // no payload: call ClipService.List again
	eventEngineStatus = "engine:status" // payload: syncer.Status
	eventSettings     = "settings:changed" // payload: services.SettingsView
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// 1. the server address comes from CLIPSYNC_SERVER_URL (environment or .env)
	if path, err := config.LoadDotEnv(); err != nil {
		return err
	} else if path != "" {
		log.Printf("config: loaded %s", path)
	}
	serverURL, err := config.ServerURL()
	if err != nil {
		return err
	}
	client := api.New(serverURL)

	// 2. settings (device id, last email), the session, and the sync engine.
	// Clip text lives in memory only (history), never on disk.
	settingsPath, err := config.DefaultPath()
	if err != nil {
		return err
	}
	settings, err := config.Open(settingsPath)
	if err != nil {
		return err
	}
	sess := session.New(settings, secrets.Keyring{}, client)
	hist := history.New(history.DefaultMax)
	clips := clipsapi.New(client, sess)

	// 3. the app: a background (tray) app. Closing every window does not quit;
	// only the tray's Quit does. A second launch shows the running instance.
	// History changes are announced from their own goroutine, coalesced:
	// the store calls back while the engine holds its lock, and delivering
	// an event to a window waits for the UI thread.
	clipsChanged := make(chan struct{}, 1)
	notifyClips := func() {
		select {
		case clipsChanged <- struct{}{}:
		default: // an announcement is already pending
		}
	}
	names := services.NewDeviceNames(sess, client, notifyClips)

	var sh *shell
	var app *application.App

	app = application.New(application.Options{
		Name:        "ClipSync",
		Description: "Your clipboard, on every computer you use.",
		Services: []application.Service{
			application.NewService(services.NewAuthService(sess)),
			application.NewService(services.NewDevicesService(sess, client, names)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.clipsync.app",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if sh != nil {
					sh.showMain()
				}
			},
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
			ActivationPolicy: application.ActivationPolicyAccessory,
		},
		Windows: application.WindowsOptions{DisableQuitOnLastWindowClosed: true},
		Linux:   application.LinuxOptions{DisableQuitOnLastWindowClosed: true},
	})

	// 4. the sync engine (it watches and writes the system clipboard), the
	// windows (hidden), tray and hotkey, and the services that need them
	engine := syncer.New(clips, hist, app.Clipboard, sess.DeviceID, syncer.Options{})
	prefs := settings.Get()
	engine.SetPaused(prefs.Paused)
	engine.SetApplyRemote(prefs.ApplyRemote)

	sh = newShell(app, sess, engine)
	hotkeys := services.NewHotkeys(app.GlobalShortcut, sh.togglePopup)
	app.RegisterService(application.NewService(services.NewClipService(services.ClipServiceDeps{
		Session:     sess,
		History:     hist,
		Clipboard:   engine, // writes are marked as ours: never pushed back
		HidePopup:   sh.hidePopup,
		Clips:       clips,
		Engine:      engine,
		DeviceNames: names,
	})))
	var tr *tray.Tray
	settingsSvc := services.NewSettingsService(settings, hotkeys, engine, func(v services.SettingsView) {
		tr.SetPaused(v.Paused) // the tray and the settings screen stay in step
		app.Event.Emit(eventSettings, v)
	})
	app.RegisterService(application.NewService(settingsSvc))
	tr = tray.New(app, tray.Actions{
		ShowClipboard: sh.showPopup, // shows the sign-in window when signed out
		OpenMain:      sh.showMain,
		SetPaused:     func(p bool) { settingsSvc.SetPaused(p) },
		Quit:          app.Quit,
	})
	tr.SetPaused(prefs.Paused)
	// Bound once the app runs: before that Wails only queues the shortcut and
	// an OS rejection would not come back to us. A failure is logged and shown
	// in Settings; the tray still works.
	appCtx, stopApp := context.WithCancel(context.Background())
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		_ = hotkeys.Bind(services.HotkeyFromSettings(settings.Get()))
		tr.Started(appCtx)
	})

	// 5. the frontend re-reads the history whenever it changes, and follows the engine
	hist.OnChange(notifyClips)
	go func() {
		for {
			select {
			case <-appCtx.Done():
				return
			case <-clipsChanged:
				app.Event.Emit(eventClipsUpdated, nil)
			}
		}
	}()
	engine.OnStatus(func(st syncer.Status) {
		app.Event.Emit(eventEngineStatus, st)
		tr.SetEngineStatus(st)
	})

	// 6. follow the session: sync while signed in, forget everything on sign-out.
	// The first time the session settles signed out, open the main window so
	// a new user sees the sign-in screen instead of only a tray icon.
	var settled atomic.Bool
	sess.OnChange(func(st session.Status) {
		app.Event.Emit(eventAuthChanged, st)
		tr.SetSession(st.State)
		switch st.State {
		case session.StateLoggedIn:
			engine.Start(appCtx) // no-op if already running (e.g. back from offline)
		case session.StateLoggedOut:
			engine.Stop() // never blocks: this may run on the engine's own goroutine
			hist.Clear()  // after Stop nothing more is written to the history
			names.Reset()
			sh.hidePopup()
		}
		if st.State != session.StateRestoring && settled.CompareAndSwap(false, true) {
			if st.State == session.StateLoggedOut {
				sh.showMain()
			}
		}
	})
	// Shutdown tasks run on the UI thread: cancel the engine but don't wait
	// for it there (its clipboard reads wait for the UI thread).
	app.OnShutdown(func() {
		stopApp()
		engine.Stop()
	})

	// 7. restore the previous session and keep it fresh in the background, then run the app
	sess.Start(appCtx)
	return app.Run()
}
