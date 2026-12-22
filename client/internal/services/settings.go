package services

import (
	"log"

	"github.com/dagim-mante/Clip-Sync/client/internal/config"
)

// SyncSettings is the engine as the settings screen controls it.
// *syncer.Engine implements it.
type SyncSettings interface {
	SetPaused(paused bool)
	SetApplyRemote(on bool)
}

// SettingsService reads and changes the app settings (bound to JS).
type SettingsService struct {
	cfg      *config.Store
	hotkeys  *Hotkeys
	engine   SyncSettings
	onChange func(SettingsView) // after every change, whoever made it (tray or screen)
}

// NewSettingsService: onChange may be nil.
func NewSettingsService(cfg *config.Store, hotkeys *Hotkeys, engine SyncSettings, onChange func(SettingsView)) *SettingsService {
	return &SettingsService{cfg: cfg, hotkeys: hotkeys, engine: engine, onChange: onChange}
}

// SettingsView is what the settings screen shows.
type SettingsView struct {
	Hotkey        string `json:"hotkey"`
	HotkeyError   string `json:"hotkeyError,omitempty"` // why the shortcut isn't active
	DefaultHotkey string `json:"defaultHotkey"`
	ApplyRemote   bool   `json:"applyRemote"`
	Paused        bool   `json:"paused"`
}

// SettingsResult is the answer to every change: the settings as they now are.
type SettingsResult struct {
	OK       bool         `json:"ok"`
	Message  string       `json:"message,omitempty"`
	Settings SettingsView `json:"settings"`
}

func (ss *SettingsService) Get() SettingsView {
	c := ss.cfg.Get()
	v := SettingsView{DefaultHotkey: DefaultHotkey, ApplyRemote: c.ApplyRemote, Paused: c.Paused}
	accel, err := ss.hotkeys.State()
	v.Hotkey = accel
	if err != nil {
		v.HotkeyError = "This shortcut is taken by another app or the system. Choose another one."
	}
	return v
}

// SetHotkey changes the popup shortcut. If the new one can't be registered
// the old one stays.
func (ss *SettingsService) SetHotkey(accel string) SettingsResult {
	if err := ss.hotkeys.Change(accel); err != nil {
		log.Printf("settings: hotkey %q: %v", accel, err)
		return SettingsResult{Message: "That shortcut can’t be used. Another app may own it; try a different one.", Settings: ss.Get()}
	}
	current, _ := ss.hotkeys.State()
	return ss.save(func(c *config.Settings) {
		c.Hotkey = current
		if current == DefaultHotkey {
			c.Hotkey = ""
		}
	})
}

// SetApplyRemote turns on or off writing clips from other devices to this
// clipboard as they arrive.
func (ss *SettingsService) SetApplyRemote(on bool) SettingsResult {
	ss.engine.SetApplyRemote(on)
	return ss.save(func(c *config.Settings) { c.ApplyRemote = on })
}

// SetPaused pauses or resumes syncing.
func (ss *SettingsService) SetPaused(paused bool) SettingsResult {
	ss.engine.SetPaused(paused)
	return ss.save(func(c *config.Settings) { c.Paused = paused })
}

func (ss *SettingsService) save(fn func(*config.Settings)) SettingsResult {
	r := SettingsResult{OK: true}
	if err := ss.cfg.Update(fn); err != nil {
		log.Printf("settings: saving: %v", err)
		r.Message = "Changed for now, but it couldn’t be saved for next time."
	}
	r.Settings = ss.Get()
	if ss.onChange != nil {
		ss.onChange(r.Settings)
	}
	return r
}

// HotkeyFromSettings is the accelerator to register at startup.
func HotkeyFromSettings(c config.Settings) string {
	if c.Hotkey != "" {
		return c.Hotkey
	}
	return DefaultHotkey
}
