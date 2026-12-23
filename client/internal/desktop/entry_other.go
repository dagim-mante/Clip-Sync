//go:build !linux

package desktop

// Register is only needed on Linux: Windows and macOS take the icon from the
// executable or the app bundle.
func Register(appID, name, comment string, icon []byte) {}
