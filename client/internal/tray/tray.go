// Package tray builds the system tray icon and its menu. It is one of the few
// Wails-aware packages (with services and main); it only wires clicks to the
// actions it is given and holds no logic of its own.
package tray

import (
	_ "embed"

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

// Actions are what the tray triggers. Each runs on its own goroutine or the
// UI thread depending on the platform: they must be safe to call from either.
type Actions struct {
	ShowClipboard func() // left click and "Show clipboard"
	OpenMain      func() // "Open ClipSync…"
	Quit          func()
}

type Tray struct {
	tray *application.SystemTray
}

// New creates the tray icon and menu. Call it before app.Run; Wails shows it
// when the application starts.
func New(app *application.App, act Actions) *Tray {
	menu := app.NewMenu()
	menu.Add("Show clipboard").OnClick(func(*application.Context) { act.ShowClipboard() })
	menu.Add("Open ClipSync…").OnClick(func(*application.Context) { act.OpenMain() })
	menu.AddSeparator()
	menu.Add("Quit ClipSync").OnClick(func(*application.Context) { act.Quit() })

	t := app.SystemTray.New().
		SetIcon(iconLight).
		SetDarkModeIcon(iconDark).
		SetTemplateIcon(iconTemplate).
		SetMenu(menu).
		OnClick(act.ShowClipboard)
	t.SetTooltip("ClipSync")
	return &Tray{tray: t}
}
