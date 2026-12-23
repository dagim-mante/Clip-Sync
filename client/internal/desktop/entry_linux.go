//go:build linux

package desktop

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Register makes sure the desktop knows ClipSync: a .desktop entry named
// after appID plus its icon, in the user's data directory. Without it GNOME
// shows a generic icon in the dock for a binary started from a folder.
//
// Nothing is written when a system package already provides the entry, or
// when the user's entry is one ClipSync didn't write. Files are only
// rewritten when something changed (e.g. the executable moved).
func Register(appID, name, comment string, icon []byte) {
	if err := register(appID, name, comment, icon); err != nil {
		log.Printf("desktop: registering the app with the desktop: %v", err)
	}
}

func register(appID, name, comment string, icon []byte) error {
	file := appID + ".desktop"
	for _, dir := range systemDataDirs() {
		if _, err := os.Stat(filepath.Join(dir, "applications", file)); err == nil {
			return nil // installed by a package: it owns the entry and icon
		}
	}

	data, err := userDataDir()
	if err != nil {
		return err
	}
	entryPath := filepath.Join(data, "applications", file)
	if old, err := os.ReadFile(entryPath); err == nil && !bytes.Contains(old, []byte(managedKey+"=true")) {
		return nil // the user's own entry: leave it alone
	}

	exe, err := executablePath()
	if err != nil {
		return fmt.Errorf("finding the executable: %w", err)
	}
	// An absolute icon path needs no icon-theme cache refresh.
	iconPath := filepath.Join(data, "icons", appID+".png")
	if err := writeIfChanged(iconPath, icon); err != nil {
		return err
	}
	entry := Entry{AppID: appID, Name: name, Comment: comment, Exec: exe, Icon: iconPath}
	return writeIfChanged(entryPath, []byte(entry.Render()))
}

func writeIfChanged(path string, content []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, content) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// Write then rename, so the desktop never reads a half-written file.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, content, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// userDataDir is $XDG_DATA_HOME, or ~/.local/share.
func userDataDir() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share"), nil
}

// systemDataDirs is $XDG_DATA_DIRS, or /usr/local/share and /usr/share.
func systemDataDirs() []string {
	var dirs []string
	for _, d := range strings.Split(os.Getenv("XDG_DATA_DIRS"), ":") {
		if filepath.IsAbs(d) {
			dirs = append(dirs, d)
		}
	}
	if len(dirs) == 0 {
		dirs = []string{"/usr/local/share", "/usr/share"}
	}
	return dirs
}
