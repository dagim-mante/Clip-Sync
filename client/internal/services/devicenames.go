package services

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

const (
	deviceNamesTimeout = 5 * time.Second
	// deviceNamesMinGap limits refreshes triggered by clips from devices we
	// don't know yet (e.g. a device that was removed: it never shows up).
	deviceNamesMinGap = 30 * time.Second
)

// DeviceNames maps device ids to their names for the clipboard history. It
// is filled from the devices list: whenever the devices screen loads it, and
// on demand when a clip comes from a device it doesn't know.
// It is not a Wails service; its methods are for Go only.
type DeviceNames struct {
	tokens interface {
		AccessToken(ctx context.Context) (string, error)
	}
	api    DevicesAPI
	notify func() // names changed: the popup should re-read the list

	mu       sync.Mutex
	names    map[string]string
	loaded   bool // at least one list arrived since the last reset
	fetching bool
	lastTry  time.Time
}

func NewDeviceNames(tokens interface {
	AccessToken(ctx context.Context) (string, error)
}, api DevicesAPI, notify func()) *DeviceNames {
	return &DeviceNames{tokens: tokens, api: api, notify: notify, names: map[string]string{}}
}

// label returns the name for id. Before the first list it is "Another
// device"; afterwards an id missing from the list is a removed device.
func (d *DeviceNames) label(id string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if name, ok := d.names[id]; ok && name != "" {
		return name
	}
	if d.loaded {
		return "Removed device"
	}
	return "Another device"
}

// want asks for a refresh in the background if any id is unknown, at most
// once per deviceNamesMinGap.
func (d *DeviceNames) want(ids []string) {
	d.mu.Lock()
	missing := false
	for _, id := range ids {
		if _, ok := d.names[id]; !ok {
			missing = true
			break
		}
	}
	if !missing || d.fetching || time.Since(d.lastTry) < deviceNamesMinGap {
		d.mu.Unlock()
		return
	}
	d.fetching, d.lastTry = true, time.Now()
	d.mu.Unlock()

	go d.fetch()
}

func (d *DeviceNames) fetch() {
	ctx, cancel := context.WithTimeout(context.Background(), deviceNamesTimeout)
	defer cancel()
	defer func() {
		d.mu.Lock()
		d.fetching = false
		d.mu.Unlock()
	}()

	token, err := d.tokens.AccessToken(ctx)
	if err != nil {
		return // signed out or offline: labels stay as they are
	}
	devices, err := d.api.ListDevices(ctx, token)
	if err != nil {
		log.Printf("devices: loading names for the clipboard history: %v", err)
		return
	}
	d.set(devices)
}

// set replaces the names with a fresh devices list.
func (d *DeviceNames) set(devices []protocol.Device) {
	names := make(map[string]string, len(devices))
	for _, dev := range devices {
		names[dev.ID] = dev.Name
	}
	d.mu.Lock()
	changed := !d.loaded || len(names) != len(d.names)
	for id, n := range names {
		if d.names[id] != n {
			changed = true
		}
	}
	d.names, d.loaded = names, true
	d.mu.Unlock()
	if changed && d.notify != nil {
		d.notify()
	}
}

// reset forgets everything (sign-out, or a device was renamed or removed).
func (d *DeviceNames) reset() {
	d.mu.Lock()
	d.names, d.loaded, d.lastTry = map[string]string{}, false, time.Time{}
	d.mu.Unlock()
}

// Reset is for main: forget the names on sign-out.
func (d *DeviceNames) Reset() { d.reset() }
