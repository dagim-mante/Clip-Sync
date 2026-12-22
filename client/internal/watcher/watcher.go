// Package watcher polls the system clipboard (there is no change event) and
// reports new text that should be synced. It never logs clipboard content.
package watcher

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// MaxBytes is the largest text the server accepts (100 KB).
const MaxBytes = 100 * 1024

// DefaultInterval is how often the clipboard is read.
const DefaultInterval = 500 * time.Millisecond

// Clipboard reads the system clipboard. *application.ClipboardManager implements it.
type Clipboard interface {
	Text() (string, bool)
}

// Hash is the clip identity the server uses: hex SHA-256 of the text.
func Hash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// Eligible reports whether text may be pushed: not empty or blank, at most
// MaxBytes, valid UTF-8 and free of NUL bytes (the server rejects the rest).
func Eligible(text string) bool {
	return strings.TrimSpace(text) != "" &&
		len(text) <= MaxBytes &&
		utf8.ValidString(text) &&
		!strings.ContainsRune(text, 0)
}

// Watcher reports clipboard text the user copied. It skips:
//   - text it has already seen (the clipboard didn't change),
//   - text we wrote ourselves (MarkWritten): the loop breaker that keeps a
//     clip from another device from being pushed straight back,
//   - text that isn't Eligible,
//   - everything while paused (but it keeps track, so un-pausing doesn't
//     upload what was copied during the pause).
type Watcher struct {
	cb       Clipboard
	interval time.Duration
	onText   func(text string)

	mu          sync.Mutex
	primed      bool   // the first read of a run is a baseline, not a copy
	lastSeen    string // hash of the clipboard at the last read
	lastWritten string // hash of the last text we wrote
	paused      bool
}

func New(cb Clipboard, interval time.Duration, onText func(text string)) *Watcher {
	if interval <= 0 {
		interval = DefaultInterval
	}
	return &Watcher{cb: cb, interval: interval, onText: onText}
}

// Run polls until ctx ends. The clipboard as it is when Run starts is taken
// as already seen: what was copied before sign-in is not uploaded.
func (w *Watcher) Run(ctx context.Context) {
	w.mu.Lock()
	w.primed = false
	w.mu.Unlock()

	t := time.NewTicker(w.interval)
	defer t.Stop()
	for {
		w.Check()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Check reads the clipboard once. A failed read is retried on the next tick.
func (w *Watcher) Check() {
	text, ok := w.cb.Text()
	if !ok {
		return
	}
	h := Hash(text)

	w.mu.Lock()
	if h == w.lastSeen {
		w.primed = true
		w.mu.Unlock()
		return
	}
	w.lastSeen = h
	baseline := !w.primed
	w.primed = true
	ours := h == w.lastWritten
	if !ours {
		// Something else is on the clipboard now: our write has been replaced,
		// so copying that same text again later is a real copy.
		w.lastWritten = ""
	}
	skip := baseline || ours || w.paused || !Eligible(text)
	w.mu.Unlock()

	if !skip && w.onText != nil {
		w.onText(text)
	}
}

// MarkWritten must be called BEFORE writing text to the clipboard, so the
// next read doesn't report our own write as a copy.
func (w *Watcher) MarkWritten(text string) {
	w.mu.Lock()
	w.lastWritten = Hash(text)
	w.mu.Unlock()
}

// CurrentHash is the hash of the clipboard at the last read ("" before any).
func (w *Watcher) CurrentHash() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.lastSeen
}

func (w *Watcher) SetPaused(p bool) {
	w.mu.Lock()
	w.paused = p
	w.mu.Unlock()
}
