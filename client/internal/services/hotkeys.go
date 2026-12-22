package services

import (
	"errors"
	"log"
	"strings"
	"sync"
)

// DefaultHotkey opens the clipboard popup from anywhere.
const DefaultHotkey = "CmdOrCtrl+Shift+V"

// ShortcutBinder registers global shortcuts with the OS.
// *application.GlobalShortcutManager implements it.
type ShortcutBinder interface {
	Register(accelerator string, callback func()) error
	Unregister(accelerator string) error
}

// Hotkeys owns the one global shortcut that opens the popup. It is not a
// Wails service; its methods are for Go only.
type Hotkeys struct {
	binder ShortcutBinder
	action func()

	mu      sync.Mutex
	current string // registered accelerator, "" if none
	wanted  string // what the user asked for (shown even when it failed)
	lastErr error
}

func NewHotkeys(binder ShortcutBinder, action func()) *Hotkeys {
	return &Hotkeys{binder: binder, action: action}
}

// Bind registers accel at startup. A failure (another app owns it) is
// logged and kept for the settings screen; the app keeps running.
func (h *Hotkeys) Bind(accel string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.wanted = accel
	if err := h.binder.Register(accel, h.action); err != nil {
		log.Printf("hotkey: %s is unavailable: %v", accel, err)
		h.lastErr = err
		return err
	}
	h.current, h.lastErr = accel, nil
	return nil
}

// Change swaps the shortcut: unregister the old one, register the new one,
// and if that fails put the old one back.
func (h *Hotkeys) Change(accel string) error {
	accel = strings.TrimSpace(accel)
	if accel == "" {
		return errors.New("choose a shortcut")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if strings.EqualFold(accel, h.current) {
		return nil
	}

	old := h.current
	if old != "" {
		if err := h.binder.Unregister(old); err != nil {
			log.Printf("hotkey: releasing %s: %v", old, err)
		}
		h.current = ""
	}
	if err := h.binder.Register(accel, h.action); err != nil {
		if old != "" {
			if rerr := h.binder.Register(old, h.action); rerr != nil {
				log.Printf("hotkey: could not restore %s: %v", old, rerr)
				h.lastErr = rerr
				return err
			}
			h.current = old
		}
		return err // the old shortcut (if any) is back; nothing to show
	}
	h.current, h.wanted, h.lastErr = accel, accel, nil
	return nil
}

// State returns the shortcut the user chose and, if it isn't active, why.
func (h *Hotkeys) State() (accel string, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.current != "" {
		return h.current, nil
	}
	return h.wanted, h.lastErr
}
