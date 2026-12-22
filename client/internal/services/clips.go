package services

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dagim-mante/Clip-Sync/client/internal/history"
	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

// previewRunes is how much of a clip the popup gets for display. The full
// text stays in Go: search runs here and Use writes it from here.
const previewRunes = 200

// Clipboard is the system clipboard as ClipService needs it.
// *application.ClipboardManager implements it.
type Clipboard interface {
	SetText(text string) bool
}

// ClipService serves the clipboard history to the popup.
type ClipService struct {
	sess      *session.Session
	hist      *history.Store
	clipboard Clipboard
	hidePopup func()
}

func NewClipService(sess *session.Session, hist *history.Store, clipboard Clipboard, hidePopup func()) *ClipService {
	return &ClipService{sess: sess, hist: hist, clipboard: clipboard, hidePopup: hidePopup}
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
	all := cs.hist.List()
	q := strings.ToLower(strings.TrimSpace(query))
	me := cs.sess.DeviceID()

	out := ClipList{Clips: make([]ClipView, 0, len(all)), Total: len(all)}
	for _, c := range all {
		if q != "" && !strings.Contains(strings.ToLower(c.Content), q) {
			continue
		}
		out.Clips = append(out.Clips, view(c, me))
	}
	return out
}

// Use copies a clip to the system clipboard and hides the popup.
func (cs *ClipService) Use(id string) ClipActionResult {
	c, ok := cs.hist.Get(id)
	if !ok {
		return ClipActionResult{Code: "not_found", Message: "This clip is gone. It may have been deleted on another device."}
	}
	if !cs.clipboard.SetText(c.Content) {
		return ClipActionResult{Code: "clipboard_error", Message: "Couldn’t write to the clipboard. Try again."}
	}
	cs.hidePopup()
	return ClipActionResult{OK: true}
}

// Delete removes a clip from the history.
func (cs *ClipService) Delete(id string) ClipActionResult {
	if !cs.hist.Remove(id) {
		return ClipActionResult{Code: "not_found", Message: "This clip is already gone."}
	}
	return ClipActionResult{OK: true}
}

func view(c protocol.Clip, myDevice string) ClipView {
	mine := myDevice != "" && c.DeviceID == myDevice
	device := "Another device"
	if mine {
		device = "This device"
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
