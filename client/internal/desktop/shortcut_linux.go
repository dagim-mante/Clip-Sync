//go:build linux

package desktop

import (
	"log"
	"os"
	"os/exec"
	"strings"
)

// Binder returns the binder to use for the popup shortcut. On GNOME under
// Wayland that is a GNOME custom shortcut; everywhere else (X11, KDE's
// portal, …) the app registers it itself.
func Binder(app ShortcutBinder) ShortcutBinder {
	if !isWayland() || !isGNOME() {
		return app
	}
	if _, err := exec.LookPath("gsettings"); err != nil {
		log.Printf("hotkey: GNOME on Wayland but gsettings is missing; trying the desktop portal")
		return app
	}
	command, err := toggleCommand()
	if err != nil {
		log.Printf("hotkey: cannot find the ClipSync executable (%v); trying the desktop portal", err)
		return app
	}
	log.Printf("hotkey: GNOME on Wayland: using a GNOME custom shortcut")
	return &gnomeBinder{run: runGsettings, command: command}
}

func runGsettings(args ...string) (string, error) {
	out, err := exec.Command("gsettings", args...).CombinedOutput()
	if err != nil {
		return "", &gsettingsError{args: args, out: strings.TrimSpace(string(out)), err: err}
	}
	return strings.TrimSpace(string(out)), nil
}

type gsettingsError struct {
	args []string
	out  string
	err  error
}

func (e *gsettingsError) Error() string {
	return "gsettings " + strings.Join(e.args, " ") + ": " + e.err.Error() + ": " + e.out
}

// isWayland matches Wails' own check (XDG_SESSION_TYPE, then WAYLAND_DISPLAY).
func isWayland() bool {
	switch strings.ToLower(os.Getenv("XDG_SESSION_TYPE")) {
	case "wayland":
		return true
	case "x11":
		return false
	}
	return os.Getenv("WAYLAND_DISPLAY") != ""
}

// isGNOME: XDG_CURRENT_DESKTOP is a colon list, e.g. "ubuntu:GNOME".
func isGNOME() bool {
	for _, d := range strings.Split(os.Getenv("XDG_CURRENT_DESKTOP"), ":") {
		if strings.EqualFold(d, "GNOME") {
			return true
		}
	}
	return false
}
