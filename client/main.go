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

	// 3. the app: services are the Go objects the frontend can call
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
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// 4. tell every window when the session changes (payload: session.Status)
	sess.OnChange(func(st session.Status) {
		app.Event.Emit("auth:changed", st)
	})

	// 5. the main window
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "ClipSync",
		Width:            1000,
		Height:           640,
		MinWidth:         760,
		MinHeight:        560,
		BackgroundColour: application.NewRGB(250, 250, 250),
		URL:              "/",
	})

	// 6. restore the previous session and keep it fresh in the background, then run the app
	sess.Start(context.Background())
	return app.Run()
}
