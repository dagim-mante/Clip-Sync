//go:build !linux

package desktop

// Binder returns the binder to use for the popup shortcut. Outside Linux the
// app registers it itself.
func Binder(app ShortcutBinder) ShortcutBinder { return app }
