// Package desktop holds the pieces that differ per desktop environment:
// where the global shortcut lives on Linux desktops that don't let apps grab
// keys themselves.
package desktop

// ToggleArg on the command line asks the running ClipSync to open or close
// the clipboard popup. Desktop-managed shortcuts launch the app with it; the
// new process hands it to the running one (single instance) and exits.
const ToggleArg = "--toggle-popup"

// ShortcutBinder registers global shortcuts. It matches
// services.ShortcutBinder and *application.GlobalShortcutManager.
type ShortcutBinder interface {
	Register(accelerator string, callback func()) error
	Unregister(accelerator string) error
}

// HasToggleArg reports whether args asks for the popup.
func HasToggleArg(args []string) bool {
	for _, a := range args {
		if a == ToggleArg {
			return true
		}
	}
	return false
}
