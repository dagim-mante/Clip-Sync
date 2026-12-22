package services

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/clipsapi"
	"github.com/dagim-mante/Clip-Sync/client/internal/history"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/client/internal/syncer"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

const clipDeleteTimeout = 10 * time.Second

// previewRunes is how much of a clip the popup gets for display. The full
// text stays in Go: search runs here and Use writes it from here.
const previewRunes = 200

// Clipboard writes to the system clipboard as the app (not as a user copy),
// so the write is not pushed back to the server. *syncer.Engine implements it.
type Clipboard interface {
	WriteClipboard(text string) bool
}

// ClipDeleter deletes a clip on the server. *clipsapi.Client implements it.
type ClipDeleter interface {
	Delete(ctx context.Context, id string) error
}

// Engine is the sync engine as the popup sees it. *syncer.Engine implements it.
type Engine interface {
	SyncNow()
	Status() syncer.Status
}

// ClipServiceDeps are ClipService's collaborators.
type ClipServiceDeps struct {
	Session     *session.Session
	History     *history.Store
	Clipboard   Clipboard
	HidePopup   func()
	Clips       ClipDeleter
	Engine      Engine
	DeviceNames *DeviceNames
}

// ClipService serves the clipboard history to the popup.
type ClipService struct {
	d ClipServiceDeps
}

func NewClipService(d ClipServiceDeps) *ClipService {
	return &ClipService{d: d}
}

// ClipView is one history entry as the popup shows it.
type ClipView struct {
	ID        string    `json:"id"`
	Preview   string    `json:"preview"` // single line, at most previewRunes
	Chars     int       `json:"chars"`   // length of the full text in characters
	Mine      bool      `json:"mine"`    // copied on this device
	Device    string    `json:"device"`  // label of the device it came from
	CreatedAt time.Time `json:"createdAt"`
}

type ClipList struct {
	Clips []ClipView `json:"clips"`
	Total int        `json:"total"` // clips in history, before filtering
}

// ClipActionResult is the answer to Use and Delete.
type ClipActionResult struct {
	OK      bool   `json:"ok"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// List returns the history newest first, filtered by query (case-insensitive,
// over the full text).
func (cs *ClipService) List(query string) ClipList {
	all := cs.d.History.List()
	q := strings.ToLower(strings.TrimSpace(query))
	me := cs.d.Session.DeviceID()

	out := ClipList{Clips: make([]ClipView, 0, len(all)), Total: len(all)}
	var others []string
	for _, c := range all {
		if c.DeviceID != me {
			others = append(others, c.DeviceID)
		}
		if q != "" && !strings.Contains(strings.ToLower(c.Content), q) {
			continue
		}
		out.Clips = append(out.Clips, cs.view(c, me))
	}
	if cs.d.DeviceNames != nil {
		cs.d.DeviceNames.want(others) // names arrive later via clips:updated
	}
	return out
}

// Use copies a clip to the system clipboard and hides the popup.
func (cs *ClipService) Use(id string) ClipActionResult {
	c, ok := cs.d.History.Get(id)
	if !ok {
		return ClipActionResult{Code: "not_found", Message: "This clip is gone. It may have been deleted on another device."}
	}
	if !cs.d.Clipboard.WriteClipboard(c.Content) {
		return ClipActionResult{Code: "clipboard_error", Message: "Couldn’t write to the clipboard. Try again."}
	}
	cs.d.HidePopup()
	return ClipActionResult{OK: true}
}

// Delete removes a clip on every device: on the server first, then here.
func (cs *ClipService) Delete(ctx context.Context, id string) ClipActionResult {
	if _, ok := cs.d.History.Get(id); !ok {
		return ClipActionResult{Code: "not_found", Message: "This clip is already gone."}
	}
	ctx, cancel := context.WithTimeout(ctx, clipDeleteTimeout)
	defer cancel()

	err := cs.d.Clips.Delete(ctx, id)
	switch {
	case err == nil, clipsapi.IsNotFound(err): // gone on the server too
		cs.d.History.Remove(id)
		return ClipActionResult{OK: true}
	case errors.Is(err, clipsapi.ErrSessionEnded):
		return ClipActionResult{Code: "session_expired", Message: "Your session ended. Sign in again."}
	case api.IsNetworkError(err):
		return ClipActionResult{Code: "network_error", Message: "Can’t reach the server. Try again when you’re online."}
	default:
		log.Printf("clips: delete %s failed: %v", id, err)
		return ClipActionResult{Code: "delete_failed", Message: "Couldn’t delete the clip. Try again."}
	}
}

// SyncNow asks the engine for an immediate sync round. Never blocks.
func (cs *ClipService) SyncNow() {
	if cs.d.Engine != nil {
		cs.d.Engine.SyncNow()
	}
}

// Status is the sync engine's state (synced, syncing, offline, ...).
func (cs *ClipService) Status() syncer.Status {
	if cs.d.Engine == nil {
		return syncer.Status{State: syncer.StateSignedOut}
	}
	return cs.d.Engine.Status()
}

func (cs *ClipService) view(c protocol.Clip, myDevice string) ClipView {
	mine := myDevice != "" && c.DeviceID == myDevice
	device := "This device"
	if !mine {
		device = "Another device"
		if cs.d.DeviceNames != nil {
			device = cs.d.DeviceNames.label(c.DeviceID)
		}
	}
	return ClipView{
		ID:        c.ID,
		Preview:   preview(c.Content),
		Chars:     utf8.RuneCountInString(c.Content),
		Mine:      mine,
		Device:    device,
		CreatedAt: c.CreatedAt,
	}
}

// preview collapses whitespace runs (newlines included) to single spaces and
// cuts the text to previewRunes characters.
func preview(s string) string {
	var b strings.Builder
	n, space := 0, false
	for _, r := range s {
		if unicode.IsSpace(r) {
			space = b.Len() > 0
			continue
		}
		if n >= previewRunes {
			b.WriteString("…")
			break
		}
		if space {
			b.WriteByte(' ')
			n++
			space = false
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}
