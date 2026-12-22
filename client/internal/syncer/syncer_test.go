package syncer

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/clipsapi"
	"github.com/dagim-mante/Clip-Sync/client/internal/history"
	"github.com/dagim-mante/Clip-Sync/client/internal/watcher"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

// fakeAPI serves a scripted server: History returns hist; each Sync call is
// answered by syncFn (default: nothing new). It records calls.
type fakeAPI struct {
	mu        sync.Mutex
	hist      protocol.HistoryResp
	histErr   error
	syncFn    func(after int64, limit int) (*protocol.SyncResp, error)
	syncCalls []syncCall
	inFlight  atomic.Int32
	maxFlight atomic.Int32
	block     chan struct{} // if set, each Sync waits for a value
	pushFn    func(content string) (*protocol.Clip, error)
	pushes    []string
	pushSeq   atomic.Int64
}

func (f *fakeAPI) Push(_ context.Context, content string) (*protocol.Clip, error) {
	f.mu.Lock()
	fn := f.pushFn
	f.mu.Unlock()
	if fn != nil {
		if c, err := fn(content); err != nil || c != nil {
			if err == nil {
				f.mu.Lock()
				f.pushes = append(f.pushes, content)
				f.mu.Unlock()
			}
			return c, err
		}
	}
	f.mu.Lock()
	f.pushes = append(f.pushes, content)
	f.mu.Unlock()
	seq := 1000 + f.pushSeq.Add(1)
	return &protocol.Clip{ID: "pushed-" + content, DeviceID: "me", Content: content, Hash: watcher.Hash(content), Seq: seq, Kind: "text"}, nil
}

func (f *fakeAPI) pushed() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.pushes...)
}

// fakeClipboard is the system clipboard.
type fakeClipboard struct {
	mu     sync.Mutex
	text   string
	writes int
}

func (c *fakeClipboard) Text() (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.text, true
}

func (c *fakeClipboard) SetText(s string) bool {
	c.mu.Lock()
	c.text = s
	c.writes++
	c.mu.Unlock()
	return true
}

func (c *fakeClipboard) get() (string, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.text, c.writes
}

// newEngine builds an engine on a fake clipboard; "me" is this device.
func newEngine(api *fakeAPI, h *history.Store, opt Options) (*Engine, *fakeClipboard) {
	cb := &fakeClipboard{}
	return New(api, h, cb, func() string { return "me" }, opt), cb
}

type syncCall struct {
	after int64
	at    time.Time
}

func (f *fakeAPI) History(context.Context) (*protocol.HistoryResp, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.histErr != nil {
		return nil, f.histErr
	}
	h := f.hist
	return &h, nil
}

func (f *fakeAPI) Sync(ctx context.Context, after int64, limit int) (*protocol.SyncResp, error) {
	n := f.inFlight.Add(1)
	defer f.inFlight.Add(-1)
	for {
		m := f.maxFlight.Load()
		if n <= m || f.maxFlight.CompareAndSwap(m, n) {
			break
		}
	}
	if f.block != nil {
		select {
		case <-f.block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	f.mu.Lock()
	f.syncCalls = append(f.syncCalls, syncCall{after, time.Now()})
	fn := f.syncFn
	f.mu.Unlock()
	if fn == nil {
		return &protocol.SyncResp{Cursor: after}, nil
	}
	return fn(after, limit)
}

func (f *fakeAPI) calls() []syncCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]syncCall(nil), f.syncCalls...)
}

func fast() Options {
	return Options{
		PollInterval:      40 * time.Millisecond,
		RequestTimeout:    time.Second,
		BackoffMin:        20 * time.Millisecond,
		BackoffMax:        80 * time.Millisecond,
		PushBackoffMin:    10 * time.Millisecond,
		PushBackoffMax:    40 * time.Millisecond,
		ClipboardInterval: 5 * time.Millisecond,
		NoJitter:          true,
	}
}

func clip(id string, seq int64) protocol.Clip {
	return protocol.Clip{ID: id, Hash: "h-" + id, Seq: seq, Content: id, Kind: "text"}
}

func tomb(id string, seq int64) protocol.Clip {
	c := clip(id, seq)
	now := time.Now()
	c.DeleteAt, c.Content = &now, ""
	return c
}

func ids(h *history.Store) []string {
	var out []string
	for _, c := range h.List() {
		out = append(out, c.ID)
	}
	return out
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func stop(t *testing.T, e *Engine) {
	t.Helper()
	select {
	case <-e.Stop():
	case <-time.After(2 * time.Second):
		t.Fatal("Stop did not end the engine's goroutines")
	}
}

func eq(a []string, b ...string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestHistoryThenPagedSyncWithOverlap(t *testing.T) {
	api := &fakeAPI{hist: protocol.HistoryResp{Clips: []protocol.Clip{clip("a", 50)}, Cursor: 50}}
	var round atomic.Int32
	api.syncFn = func(after int64, limit int) (*protocol.SyncResp, error) {
		if round.Load() > 0 {
			return &protocol.SyncResp{Cursor: after}, nil
		}
		switch after {
		case 30: // first page: cursor 50 minus overlap 20
			return &protocol.SyncResp{Clips: []protocol.Clip{clip("a", 50), clip("b", 51)}, Cursor: 51, HasMore: true}, nil
		case 51: // second page continues exactly at the cursor
			round.Add(1)
			return &protocol.SyncResp{Clips: []protocol.Clip{clip("c", 52)}, Cursor: 52}, nil
		}
		t.Errorf("unexpected after=%d", after)
		return &protocol.SyncResp{Cursor: after}, nil
	}
	h := history.New(10)
	e := newEngineOnly(api, h, fast())
	e.Start(context.Background())
	defer stop(t, e)

	eventually(t, "both pages applied", func() bool { return eq(ids(h), "c", "b", "a") })
	eventually(t, "next round starts at the new cursor minus overlap", func() bool {
		for _, c := range api.calls() {
			if c.after == 32 {
				return true
			}
		}
		return false
	})
	if st := e.Status(); st.State != StateSynced || st.LastSync == nil {
		t.Errorf("status = %+v", st)
	}
}

func TestTombstoneRemovesAndBumpMovesToTop(t *testing.T) {
	api := &fakeAPI{hist: protocol.HistoryResp{Clips: []protocol.Clip{clip("a", 1), clip("b", 2), clip("c", 3)}, Cursor: 3}}
	var once atomic.Bool
	api.syncFn = func(after int64, limit int) (*protocol.SyncResp, error) {
		if once.CompareAndSwap(false, true) {
			// out of seq order on purpose: the engine sorts by seq
			return &protocol.SyncResp{Clips: []protocol.Clip{clip("a", 5), tomb("b", 4)}, Cursor: 5}, nil
		}
		return &protocol.SyncResp{Cursor: 5}, nil
	}
	h := history.New(10)
	e := newEngineOnly(api, h, fast())
	e.Start(context.Background())
	defer stop(t, e)

	eventually(t, "b removed and a bumped above c", func() bool { return eq(ids(h), "a", "c") })
}

func TestBackoffAfterErrorsThenRecovers(t *testing.T) {
	api := &fakeAPI{hist: protocol.HistoryResp{Cursor: 0}}
	var n atomic.Int32
	api.syncFn = func(after int64, limit int) (*protocol.SyncResp, error) {
		if n.Add(1) <= 4 {
			return nil, errors.New("server down")
		}
		return &protocol.SyncResp{Cursor: after}, nil
	}
	h := history.New(10)
	var states []State
	var smu sync.Mutex
	e := newEngineOnly(api, h, fast())
	e.OnStatus(func(s Status) { smu.Lock(); states = append(states, s.State); smu.Unlock() })
	e.Start(context.Background())
	defer stop(t, e)

	eventually(t, "recovery", func() bool { return len(api.calls()) >= 7 })
	c := api.calls()
	// Gaps after failures 1..4: 20, 40, 80, 80 ms (capped); then the 40 ms interval.
	want := []time.Duration{20, 40, 80, 80, 40}
	for i, w := range want {
		gap := c[i+1].at.Sub(c[i].at)
		lo := w * time.Millisecond * 8 / 10
		if gap < lo {
			t.Errorf("gap %d = %v, want about %v ms", i, gap, w)
		}
	}
	smu.Lock()
	defer smu.Unlock()
	sawOffline, endsSynced := false, states[len(states)-1] == StateSynced
	for _, s := range states {
		sawOffline = sawOffline || s == StateOffline
	}
	if !sawOffline || !endsSynced {
		t.Errorf("states = %v", states)
	}
}

func TestNoOverlappingRounds(t *testing.T) {
	api := &fakeAPI{hist: protocol.HistoryResp{}, block: make(chan struct{})}
	e := newEngineOnly(api, history.New(10), fast())
	e.Start(context.Background())
	defer stop(t, e)

	// Ask for many rounds while the first is stuck; ticks pass too.
	for i := 0; i < 10; i++ {
		e.SyncNow()
		time.Sleep(10 * time.Millisecond)
	}
	for i := 0; i < 3; i++ {
		api.block <- struct{}{}
	}
	eventually(t, "three rounds", func() bool { return len(api.calls()) >= 3 })
	if m := api.maxFlight.Load(); m != 1 {
		t.Fatalf("max concurrent sync requests = %d", m)
	}
	close(api.block)
}

func TestSyncNowRunsAtOnceAndResetsTimer(t *testing.T) {
	opt := fast()
	opt.PollInterval = 300 * time.Millisecond
	api := &fakeAPI{hist: protocol.HistoryResp{}}
	e := newEngineOnly(api, history.New(10), opt)
	start := time.Now()
	e.Start(context.Background())
	defer stop(t, e)

	time.Sleep(100 * time.Millisecond)
	e.SyncNow()
	eventually(t, "manual round", func() bool { return len(api.calls()) >= 1 })
	manual := api.calls()[0].at
	if d := manual.Sub(start); d > 250*time.Millisecond {
		t.Fatalf("SyncNow round came after %v: it waited for the tick", d)
	}
	eventually(t, "next tick", func() bool { return len(api.calls()) >= 2 })
	if gap := api.calls()[1].at.Sub(manual); gap < 250*time.Millisecond {
		t.Fatalf("next round %v after the manual one: the timer was not reset", gap)
	}
}

func TestSessionEndedStopsEngine(t *testing.T) {
	api := &fakeAPI{hist: protocol.HistoryResp{}}
	api.syncFn = func(int64, int) (*protocol.SyncResp, error) { return nil, clipsapi.ErrSessionEnded }
	e := newEngineOnly(api, history.New(10), fast())
	e.Start(context.Background())

	eventually(t, "signed out", func() bool { return e.Status().State == StateSignedOut && len(api.calls()) == 1 })
	time.Sleep(150 * time.Millisecond)
	if n := len(api.calls()); n != 1 {
		t.Fatalf("engine kept syncing after the session ended: %d calls", n)
	}
	stop(t, e) // already exited: Stop returns at once

	// It can start again after the next sign-in.
	api.mu.Lock()
	api.syncFn = nil
	api.mu.Unlock()
	e.Start(context.Background())
	eventually(t, "restarted", func() bool { return e.Status().State == StateSynced })
	stop(t, e)
}

func TestHistoryErrorRetriesAndSessionEndStops(t *testing.T) {
	api := &fakeAPI{histErr: clipsapi.ErrSessionEnded}
	e := newEngineOnly(api, history.New(10), fast())
	e.Start(context.Background())
	eventually(t, "signed out", func() bool { return e.Status().State == StateSignedOut })
	stop(t, e)
}

func TestStopEndsGoroutinesAndNothingIsAppliedAfter(t *testing.T) {
	api := &fakeAPI{hist: protocol.HistoryResp{}}
	var seq atomic.Int64
	api.syncFn = func(after int64, limit int) (*protocol.SyncResp, error) {
		s := seq.Add(1)
		return &protocol.SyncResp{Clips: []protocol.Clip{clip("x"+string(rune('a'+s%26)), 100+s)}, Cursor: 100 + s}, nil
	}
	h := history.New(500)
	e := newEngineOnly(api, h, Options{PollInterval: time.Millisecond, BackoffMin: time.Millisecond, NoJitter: true})
	e.Start(context.Background())
	eventually(t, "some rounds", func() bool { return len(api.calls()) > 5 })

	stop(t, e)
	h.Clear()
	time.Sleep(30 * time.Millisecond)
	if n := len(h.List()); n != 0 {
		t.Fatalf("%d clips applied after Stop", n)
	}
	if st := e.Status().State; st != StateSignedOut {
		t.Fatalf("state after Stop = %s", st)
	}
}

func TestStartIsIdempotentAndRestartWaitsForOldRun(t *testing.T) {
	api := &fakeAPI{hist: protocol.HistoryResp{}}
	e := newEngineOnly(api, history.New(10), fast())
	ctx := context.Background()
	e.Start(ctx)
	e.Start(ctx) // no second run
	eventually(t, "running", func() bool { return e.Status().State == StateSynced })
	e.Stop()
	e.Start(ctx) // waits for the old run, then runs
	eventually(t, "running again", func() bool { return e.Status().State == StateSynced })
	if m := api.maxFlight.Load(); m > 1 {
		t.Fatalf("two runs overlapped (max in flight %d)", m)
	}
	stop(t, e)
}

func newEngineOnly(api *fakeAPI, h *history.Store, opt Options) *Engine {
	e, _ := newEngine(api, h, opt)
	return e
}
