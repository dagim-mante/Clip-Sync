// helper module to supply the device name and platform os
package platform

import (
	"os"
	"runtime"
	"strings"
)

const maxDeviceNameRunes = 100 // matches the server's validation

// Name returns the platform string the server accepts: windows, macos or linux.
// Anything else returns "" and the server records the device as "unknown".
func Name() string {
	switch runtime.GOOS {
	case "windows":
		return "windows"
	case "darwin":
		return "macos"
	case "linux":
		return "linux"
	}
	return ""
}

// DeviceName returns a readable name for this computer (its hostname).
func DeviceName() string {
	name, err := os.Hostname()
	name = strings.TrimSpace(name)
	if err != nil || name == "" {
		return "My Computer"
	}
	if r := []rune(name); len(r) > maxDeviceNameRunes {
		name = string(r[:maxDeviceNameRunes])
	}
	return name
}
