package main

import (
	"context"
	"embed"
	"log"
	"sync/atomic"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/config"
	"github.com/dagim-mante/Clip-Sync/client/internal/history"
	"github.com/dagim-mante/Clip-Sync/client/internal/secrets"
	"github.com/dagim-mante/Clip-Sync/client/internal/services"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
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

	// 2. settings (device id, last email) and the session on top of them
	settingsPath, err := config.DefaultPath()
	if err != nil {
		return err
	}
	settings, err := config.Open(settingsPath)
	if err != nil {
		return err
	}
	sess := session.New(settings, secrets.Keyring{}, client)
	hist := history.New(history.DefaultMax) // clip text lives in memory only

	// 3. the app: a background (tray) app. Closing every window does not quit;
	// only the tray's Quit does. A second launch shows the running instance.
	var sh *shell
	app := application.New(application.Options{
		Name:        "ClipSync",
		Description: "Your clipboard, on every computer you use.",
		Services: []application.Service{
			application.NewService(services.NewAuthService(sess)),
			application.NewService(services.NewDevicesService(sess, client)),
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

	// 4. windows (hidden), tray and hotkey; services that need them
	sh = newShell(app, sess)
	app.RegisterService(application.NewService(services.NewClipService(sess, hist, app.Clipboard, sh.hidePopup)))
	tray.New(app, tray.Actions{
		ShowClipboard: sh.showPopup,
		OpenMain:      sh.showMain,
		Quit:          app.Quit,
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		_ = sh.registerHotkey(DefaultHotkey) // failure is logged; the tray still works
	})

	// 5. the popup re-reads the history whenever it changes
	hist.OnChange(func() { app.Event.Emit("clips:updated", nil) })
	seedDemoClips(hist, sess.DeviceID())

	// 6. tell every window when the session changes (payload: session.Status).
	// The first time the session settles signed out, open the main window so
	// a new user sees the sign-in screen instead of only a tray icon.
	var settled atomic.Bool
	sess.OnChange(func(st session.Status) {
		app.Event.Emit("auth:changed", st)
		if st.State == session.StateLoggedOut {
			hist.Clear() // another account may sign in next
		}
		if st.State != session.StateRestoring && settled.CompareAndSwap(false, true) {
			if st.State == session.StateLoggedOut {
				sh.showMain()
			}
		}
	})

	// 7. restore the previous session and keep it fresh in the background, then run the app
	sess.Start(context.Background())
	return app.Run()
}
