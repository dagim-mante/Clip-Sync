//go:build linux

package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegister(t *testing.T) {
	data, sys := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_DATA_DIRS", sys)
	t.Setenv("APPIMAGE", "/opt/ClipSync.AppImage")

	if err := register("com.clipsync.app", "ClipSync", "c", []byte("png")); err != nil {
		t.Fatal(err)
	}
	entryPath := filepath.Join(data, "applications", "com.clipsync.app.desktop")
	entry, err := os.ReadFile(entryPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(entry), `Exec="/opt/ClipSync.AppImage"`) {
		t.Errorf("entry:\n%s", entry)
	}
	iconPath := filepath.Join(data, "icons", "com.clipsync.app.png")
	if !strings.Contains(string(entry), "Icon="+iconPath) {
		t.Errorf("entry has no icon path:\n%s", entry)
	}
	if icon, _ := os.ReadFile(iconPath); string(icon) != "png" {
		t.Errorf("icon = %q", icon)
	}

	// The app moved: the entry follows.
	t.Setenv("APPIMAGE", "/home/me/ClipSync.AppImage")
	if err := register("com.clipsync.app", "ClipSync", "c", []byte("png")); err != nil {
		t.Fatal(err)
	}
	if entry, _ := os.ReadFile(entryPath); !strings.Contains(string(entry), "/home/me/ClipSync.AppImage") {
		t.Errorf("entry not updated:\n%s", entry)
	}

	// The user's own entry is never touched.
	if err := os.WriteFile(entryPath, []byte("[Desktop Entry]\nName=Mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := register("com.clipsync.app", "ClipSync", "c", []byte("png")); err != nil {
		t.Fatal(err)
	}
	if entry, _ := os.ReadFile(entryPath); string(entry) != "[Desktop Entry]\nName=Mine\n" {
		t.Errorf("user entry overwritten:\n%s", entry)
	}
}

func TestRegisterSkipsPackagedInstall(t *testing.T) {
	data, sys := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_DATA_DIRS", sys)
	if err := os.MkdirAll(filepath.Join(sys, "applications"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sys, "applications", "com.clipsync.app.desktop"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := register("com.clipsync.app", "ClipSync", "c", []byte("png")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(data, "applications")); !os.IsNotExist(err) {
		t.Errorf("wrote a user entry although a package provides one (err %v)", err)
	}
}
