// Package config persists the non-secret settings the app needs between runs
// (device id, email, name) and reads the server address from the environment.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
)

type Settings struct {
	// DeviceID identifies this installation to the server. It survives sign-out
	// on purpose, so signing back in reuses the same entry in the device list.
	DeviceID string `json:"deviceId"`
	// Email is the last account used: it prefills the sign-in form.
	Email string `json:"email"`
	Name  string `json:"name"`

	// Hotkey opens the clipboard popup, e.g. "CmdOrCtrl+Shift+V"; empty
	// means the default.
	Hotkey string `json:"hotkey,omitempty"`
	// ApplyRemote writes clips from other devices to this clipboard as they arrive.
	ApplyRemote bool `json:"applyRemote"`
	// Paused stops syncing in both directions.
	Paused bool `json:"paused"`
}

type Store struct {
	mu   sync.Mutex
	path string
	cur  Settings
}

// DefaultPath is <user config dir>/ClipSync/settings.json
// (for example %AppData%\ClipSync\settings.json on Windows).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ClipSync", "settings.json"), nil
}

// Open loads the settings file, or starts from defaults on first run. An
// unreadable (corrupt) file is treated like a first run instead of blocking startup.
func Open(path string) (*Store, error) {
	s := &Store{path: path}

	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// first run
	case err != nil:
		return nil, err
	default:
		var loaded Settings
		if err := json.Unmarshal(data, &loaded); err != nil {
			log.Printf("config: %s is unreadable (%v); starting fresh", path, err)
		} else {
			s.cur = loaded
		}
	}
	return s, nil
}

func (s *Store) Get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cur
}

func (s *Store) Update(fn func(*Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := s.cur
	fn(&next)
	if err := s.save(next); err != nil {
		return err
	}
	s.cur = next
	return nil
}

// save writes to a temp file and renames it, so a crash can't leave a half-written file.
func (s *Store) save(v Settings) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "settings-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}
