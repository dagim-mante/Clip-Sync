package main

import (
	"context"
	"embed"

	"log"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/config"
	"github.com/dagim-mante/Clip-Sync/client/internal/secrets"
	"github.com/dagim-mante/Clip-Sync/client/internal/services"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/wailsapp/wails/v3/pkg/application"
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
	// 1. settings (server address, device id) and the session on top of them
	settingsPath, err := config.DefaultPath()
	if err != nil {
		return err
	}
	settings, err := config.Open(settingsPath)
	if err != nil {
		return err
	}
	sess := session.New(settings, secrets.Keyring{}, func(baseURL string) session.AuthAPI {
		return api.New(baseURL)
	})

	// 2. the app: services are the Go objects the frontend can call
	app := application.New(application.Options{
		Name:        "ClipSync",
		Description: "Your clipboard, on every computer you use.",
		Services: []application.Service{
			application.NewService(services.NewAuthService(sess)),
			application.NewService(services.NewDevicesService(sess, func(baseURL string) services.DevicesAPI {
				return api.New(baseURL)
			})),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// 3. tell every window when the session changes (payload: session.Status)
	sess.OnChange(func(st session.Status) {
		app.Event.Emit("auth:changed", st)
	})

	// 4. the main window
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "ClipSync",
		Width:            1000,
		Height:           640,
		MinWidth:         760,
		MinHeight:        560,
		BackgroundColour: application.NewRGB(244, 246, 243),
		URL:              "/",
	})

	// 5. restore the previous session in the background, then run the app
	sess.Start(context.Background())
	return app.Run()
}
