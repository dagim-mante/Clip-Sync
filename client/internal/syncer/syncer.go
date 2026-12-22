// Package syncer is the background sync engine. While signed in it:
//   - fills the history from the server and polls for clips from other devices,
//   - watches the local clipboard and pushes new text through a bounded outbox,
//   - optionally writes the newest clip from another device to the clipboard.
//
// It has no Wails imports and is tested with fakes for the clipboard and the
// clips API. It never logs clipboard content, only lengths and ids.
package syncer

import (
	"context"
	"errors"
	"log"
	"math/rand/v2"
	"sort"
	"sync"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/clipsapi"
	"github.com/dagim-mante/Clip-Sync/client/internal/history"
	"github.com/dagim-mante/Clip-Sync/client/internal/watcher"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

// ClipsAPI is the server API the engine uses. *clipsapi.Client implements it.
type ClipsAPI interface {
	Push(ctx context.Context, content string) (*protocol.Clip, error)
	History(ctx context.Context) (*protocol.HistoryResp, error)
	Sync(ctx context.Context, after int64, limit int) (*protocol.SyncResp, error)
}

// Clipboard is the system clipboard. *application.ClipboardManager implements it.
type Clipboard interface {
	Text() (string, bool)
	SetText(text string) bool
}

// State is what the engine is doing, for the tray and the popup.
type State string

const (
	StateSynced    State = "synced"
	StateSyncing   State = "syncing"
	StateOffline   State = "offline"
	StatePaused    State = "paused"
	StateSignedOut State = "signed_out"
)

// Status is sent to the frontend as JSON (engine:status).
type Status struct {
	State    State      `json:"state"`
	LastSync *time.Time `json:"lastSync"`
}

// Options tunes the timing; zero values take the defaults. Tests shrink them.
type Options struct {
	PollInterval      time.Duration // between rounds when healthy (2 s)
	RequestTimeout    time.Duration // per request (5 s)
	BackoffMin        time.Duration // poll: first delay after an error (2 s)
	BackoffMax        time.Duration // poll: longest delay after errors (30 s)
	PushBackoffMin    time.Duration // push: first retry delay (1 s)
	PushBackoffMax    time.Duration // push: longest retry delay (30 s)
	ClipboardInterval time.Duration // clipboard reads (500 ms)
	OutboxSize        int           // queued pushes before the oldest is dropped (50)
	Overlap           int64         // re-read this many seqs before the cursor (20)
	PageSize          int           // clips per sync request (100)
	NoJitter          bool          // tests: exact delays
}

func (o *Options) defaults() {
	def := func(d *time.Duration, v time.Duration) {
		if *d <= 0 {
			*d = v
		}
	}
	def(&o.PollInterval, 2*time.Second)
	def(&o.RequestTimeout, 5*time.Second)
	def(&o.BackoffMin, 2*time.Second)
	def(&o.BackoffMax, 30*time.Second)
	def(&o.PushBackoffMin, time.Second)
	def(&o.PushBackoffMax, 30*time.Second)
	def(&o.ClipboardInterval, watcher.DefaultInterval)
	if o.OutboxSize <= 0 {
		o.OutboxSize = 50
	}
	if o.Overlap <= 0 {
		o.Overlap = 20
	}
	if o.PageSize <= 0 {
		o.PageSize = 100
	}
}

type Engine struct {
	api      ClipsAPI
	hist     *history.Store
	cb       Clipboard
	myDevice func() string
	opt      Options

	syncNow chan struct{} // buffered(1): a manual "sync now" request

	// run lifecycle
	runMu    sync.Mutex
	cancel   context.CancelFunc
	done     chan struct{}
	lastDone chan struct{} // the most recent run's done, kept after Stop

	// applyMu makes "is this run still current?" and "write to history"
	// atomic, so nothing is written to the history after Stop returns.
	// No callback that may wait for the UI thread runs while it is held:
	// Stop is called from the UI thread at shutdown.
	applyMu sync.Mutex

	mu          sync.Mutex
	base        State // what the run is doing; Status shows paused on top
	lastSync    *time.Time
	published   State
	onStatus    func(Status)
	paused      bool
	applyRemote bool
	watch       *watcher.Watcher // the current run's, nil when not running
	out         *outbox          // the current run's, nil when not running
	remoteSeq   int64            // newest seq considered for applyRemote
}

// New creates a stopped engine. myDevice returns this device's id, to tell
// our clips from other devices'.
func New(api ClipsAPI, hist *history.Store, cb Clipboard, myDevice func() string, opt Options) *Engine {
	opt.defaults()
	return &Engine{
		api:       api,
		hist:      hist,
		cb:        cb,
		myDevice:  myDevice,
		opt:       opt,
		syncNow:   make(chan struct{}, 1),
		base:      StateSignedOut,
		published: StateSignedOut,
	}
}

// OnStatus sets the function called when the State changes (not on every
// successful round: LastSync alone does not notify). It runs on the engine's
// goroutines with no engine lock held.
func (e *Engine) OnStatus(fn func(Status)) {
	e.mu.Lock()
	e.onStatus = fn
	e.mu.Unlock()
}

func (e *Engine) Status() Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.statusLocked()
}

func (e *Engine) statusLocked() Status {
	st := Status{State: e.base, LastSync: e.lastSync}
	if e.paused && e.base != StateSignedOut {
		st.State = StatePaused
	}
	return st
}

// SetPaused stops or resumes syncing in both directions. Copies made while
// paused are never uploaded; clips queued before the pause are dropped.
func (e *Engine) SetPaused(p bool) {
	e.mu.Lock()
	e.paused = p
	w, out := e.watch, e.out
	e.mu.Unlock()
	if w != nil {
		w.SetPaused(p)
	}
	if p && out != nil {
		if n := out.clear(); n > 0 {
			log.Printf("syncer: paused, dropped %d queued clip(s)", n)
		}
	}
	e.publish()
	if !p {
		e.SyncNow()
	}
}

func (e *Engine) Paused() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.paused
}

// SetApplyRemote turns on or off writing the newest clip from another device
// to the local clipboard as it arrives.
func (e *Engine) SetApplyRemote(on bool) {
	e.mu.Lock()
	e.applyRemote = on
	e.mu.Unlock()
}

// WriteClipboard writes text to the system clipboard as ours: the watcher
// is told first, so the write is not pushed back as a new copy.
func (e *Engine) WriteClipboard(text string) bool {
	e.mu.Lock()
	w := e.watch
	e.mu.Unlock()
	if w != nil {
		w.MarkWritten(text)
	}
	return e.cb.SetText(text)
}

// Start runs the engine until ctx ends or Stop is called. It is a no-op while
// a run is active. After a Stop it starts a new run once the old one has
// fully exited. Never blocks.
func (e *Engine) Start(ctx context.Context) {
	e.runMu.Lock()
	defer e.runMu.Unlock()
	if e.cancel != nil {
		return // already running
	}
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	prev := e.lastDone
	e.cancel, e.done, e.lastDone = cancel, done, done
	go func() {
		defer close(done)
		if prev != nil {
			<-prev // the previous run has exited: no two runs overlap
		}
		e.run(runCtx, cancel)
		e.runMu.Lock()
		if e.done == done { // not replaced by a newer Start
			e.cancel, e.done = nil, nil
		}
		e.runMu.Unlock()
		cancel()
	}()
}

// Stop ends the current run and returns a channel closed once all of its
// goroutines have exited. It never blocks, so it is safe to call from a
// session callback that the engine itself triggered, and from the UI thread.
// After Stop returns nothing more is written to the history.
func (e *Engine) Stop() <-chan struct{} {
	e.runMu.Lock()
	cancel, done := e.cancel, e.done
	e.cancel, e.done = nil, nil
	e.runMu.Unlock()

	if cancel == nil {
		closed := make(chan struct{})
		close(closed)
		return closed
	}
	e.applyMu.Lock()
	cancel()
	e.applyMu.Unlock()
	e.setState(StateSignedOut, nil)
	return done
}

// SyncNow asks for a round right away (e.g. the popup opened). Never blocks.
func (e *Engine) SyncNow() {
	select {
	case e.syncNow <- struct{}{}:
	default:
	}
}

// run is one signed-in session of syncing. end cancels it from inside
// (the session ended).
func (e *Engine) run(ctx context.Context, end context.CancelFunc) {
	out := newOutbox(e.opt.OutboxSize)
	w := watcher.New(e.cb, e.opt.ClipboardInterval, out.add)
	e.mu.Lock()
	w.SetPaused(e.paused)
	e.watch, e.out = w, out
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		if e.watch == w {
			e.watch, e.out = nil, nil
		}
		e.mu.Unlock()
	}()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); w.Run(ctx) }()
	go func() { defer wg.Done(); e.pushLoop(ctx, out, end) }()
	defer wg.Wait()
	defer end() // stop the watcher and the pusher when polling stops

	e.report(ctx, StateSyncing, nil)
	cursor, ok := e.loadHistory(ctx)
	if !ok {
		return
	}
	e.pollLoop(ctx, cursor)
}

// pushLoop sends queued copies one at a time. Network and server errors are
// retried with backoff (pushing is idempotent: the server dedupes by
// content); a rejected request (4xx) is dropped.
func (e *Engine) pushLoop(ctx context.Context, out *outbox, end context.CancelFunc) {
	backoff := e.opt.PushBackoffMin
	for {
		text, ok := out.peek(ctx)
		if !ok {
			return
		}
		rctx, cancel := context.WithTimeout(ctx, e.opt.RequestTimeout)
		clip, err := e.api.Push(rctx, text)
		cancel()
		switch {
		case ctx.Err() != nil:
			return
		case err == nil:
			out.pop(text)
			backoff = e.opt.PushBackoffMin
			log.Printf("syncer: pushed clip %s (%d bytes)", clip.ID, len(text))
			e.apply(ctx, func() {
				e.hist.Upsert(*clip)
				e.noteSeq(clip.Seq)
			})
		case errors.Is(err, clipsapi.ErrSessionEnded):
			e.report(ctx, StateSignedOut, nil)
			end()
			return
		case clipsapi.IsClientError(err):
			out.pop(text)
			log.Printf("syncer: server rejected a clip (%d bytes), dropped: %v", len(text), err)
		default:
			log.Printf("syncer: push failed (%d bytes), retrying in %s: %v", len(text), backoff, err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(e.jitter(backoff)):
			}
			backoff = min(backoff*2, e.opt.PushBackoffMax)
		}
	}
}

func (e *Engine) pollLoop(ctx context.Context, cursor int64) {
	delay := e.opt.PollInterval
	backoff := e.opt.BackoffMin
	timer := time.NewTimer(delay)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		case <-e.syncNow:
			if !timer.Stop() {
				select { // drain a tick that fired meanwhile
				case <-timer.C:
				default:
				}
			}
		}

		if e.Paused() {
			timer.Reset(e.opt.PollInterval)
			continue
		}

		// One round at a time: the timer is only re-armed after the round,
		// so ticks during a slow round are skipped, not queued.
		next, err := e.round(ctx, cursor)
		switch {
		case ctx.Err() != nil:
			return
		case errors.Is(err, clipsapi.ErrSessionEnded):
			e.report(ctx, StateSignedOut, nil)
			return
		case err != nil:
			log.Printf("syncer: sync failed, retrying in %s: %v", backoff, err)
			e.report(ctx, StateOffline, nil)
			delay = e.jitter(backoff)
			backoff = min(backoff*2, e.opt.BackoffMax)
		default:
			cursor = next
			e.applyNewestRemote(ctx)
			now := time.Now()
			e.report(ctx, StateSynced, &now)
			delay = e.opt.PollInterval
			backoff = e.opt.BackoffMin
		}
		timer.Reset(delay)
	}
}

// loadHistory fills the history from the server and returns the cursor to
// sync from. It retries with backoff until it succeeds, the run ends, or the
// session does. ok is false when the run should stop.
func (e *Engine) loadHistory(ctx context.Context) (cursor int64, ok bool) {
	backoff := e.opt.BackoffMin
	for {
		rctx, cancel := context.WithTimeout(ctx, e.opt.RequestTimeout)
		resp, err := e.api.History(rctx)
		cancel()
		switch {
		case ctx.Err() != nil:
			return 0, false
		case errors.Is(err, clipsapi.ErrSessionEnded):
			e.report(ctx, StateSignedOut, nil)
			return 0, false
		case err == nil:
			if !e.apply(ctx, func() {
				e.hist.Replace(resp.Clips)
				// What was already there is history, not news: only clips
				// that arrive from now on may be written to the clipboard.
				e.noteSeq(resp.Cursor)
				for _, c := range resp.Clips {
					e.noteSeq(c.Seq)
				}
			}) {
				return 0, false
			}
			now := time.Now()
			e.report(ctx, StateSynced, &now)
			return resp.Cursor, true
		}

		log.Printf("syncer: loading history failed, retrying in %s: %v", backoff, err)
		e.report(ctx, StateOffline, nil)
		select {
		case <-ctx.Done():
			return 0, false
		case <-e.syncNow:
		case <-time.After(e.jitter(backoff)):
		}
		backoff = min(backoff*2, e.opt.BackoffMax)
	}
}

// round fetches everything after the cursor, page by page, and applies it.
// The first page starts Overlap seqs early: a seq that was taken but
// committed late (after a higher one) would otherwise be skipped forever.
// Upsert by id makes re-reading harmless.
func (e *Engine) round(ctx context.Context, cursor int64) (int64, error) {
	after := max(cursor-e.opt.Overlap, 0)
	for {
		rctx, cancel := context.WithTimeout(ctx, e.opt.RequestTimeout)
		resp, err := e.api.Sync(rctx, after, e.opt.PageSize)
		cancel()
		if err != nil {
			return cursor, err
		}
		if !e.apply(ctx, func() { e.applyChanges(resp.Clips) }) {
			return cursor, ctx.Err()
		}
		cursor = max(cursor, resp.Cursor)
		if !resp.HasMore || resp.Cursor <= after {
			return cursor, nil
		}
		after = resp.Cursor
	}
}

// applyChanges applies one page in seq order: tombstones remove, the rest upsert.
func (e *Engine) applyChanges(clips []protocol.Clip) {
	sort.Slice(clips, func(i, j int) bool { return clips[i].Seq < clips[j].Seq })
	var live []protocol.Clip
	var gone []string
	for _, c := range clips {
		if c.DeleteAt != nil {
			gone = append(gone, c.ID)
		} else {
			live = append(live, c)
		}
	}
	if len(gone) > 0 {
		e.hist.Remove(gone...)
	}
	if len(live) > 0 {
		e.hist.Upsert(live...)
	}
}

// applyNewestRemote writes the newest clip to the clipboard when the
// applyRemote setting is on, it came from another device, it is new since
// the last check, and the clipboard doesn't already hold that text.
// The clipboard calls wait for the UI thread, so they run without applyMu.
func (e *Engine) applyNewestRemote(ctx context.Context) {
	clips := e.hist.List()
	if len(clips) == 0 {
		return
	}
	top := clips[0]

	e.mu.Lock()
	isNew := top.Seq > e.remoteSeq
	e.remoteSeq = max(e.remoteSeq, top.Seq)
	on := e.applyRemote && !e.paused
	e.mu.Unlock()

	if !on || !isNew || top.DeviceID == e.myDevice() || ctx.Err() != nil {
		return
	}
	if cur, ok := e.cb.Text(); ok && watcher.Hash(cur) == top.Hash {
		return // already there
	}
	if ctx.Err() == nil && e.WriteClipboard(top.Content) {
		log.Printf("syncer: applied clip %s from device %s to the clipboard", top.ID, top.DeviceID)
	}
}

// noteSeq records seq as seen for applyRemote (our own pushes, history).
func (e *Engine) noteSeq(seq int64) {
	e.mu.Lock()
	e.remoteSeq = max(e.remoteSeq, seq)
	e.mu.Unlock()
}

// apply runs fn only if the run is still current; false if it was stopped.
func (e *Engine) apply(ctx context.Context, fn func()) bool {
	e.applyMu.Lock()
	defer e.applyMu.Unlock()
	if ctx.Err() != nil {
		return false
	}
	fn()
	return true
}

// report sets the state on behalf of a run, unless that run was stopped
// (Stop has already reported signed_out; a late report must not undo it).
func (e *Engine) report(ctx context.Context, st State, lastSync *time.Time) {
	e.applyMu.Lock()
	current := ctx.Err() == nil
	if current {
		e.setBase(st, lastSync)
	}
	e.applyMu.Unlock()
	if current {
		e.publish() // outside applyMu: the callback may wait for the UI thread
	}
}

func (e *Engine) setState(st State, lastSync *time.Time) {
	e.setBase(st, lastSync)
	e.publish()
}

func (e *Engine) setBase(st State, lastSync *time.Time) {
	e.mu.Lock()
	e.base = st
	if lastSync != nil {
		t := *lastSync
		e.lastSync = &t
	}
	e.mu.Unlock()
}

// publish notifies OnStatus if the visible state changed. It always reports
// the current state, so a late call can't bring back an outdated one.
func (e *Engine) publish() {
	e.mu.Lock()
	st := e.statusLocked()
	changed := st.State != e.published
	e.published = st.State
	cb := e.onStatus
	e.mu.Unlock()
	if changed && cb != nil {
		cb(st)
	}
}

// jitter spreads retries by ±20% so many clients don't retry in lockstep.
func (e *Engine) jitter(d time.Duration) time.Duration {
	if e.opt.NoJitter {
		return d
	}
	return time.Duration(float64(d) * (0.8 + 0.4*rand.Float64()))
}
