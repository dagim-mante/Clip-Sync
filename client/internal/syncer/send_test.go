package syncer

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	apipkg "github.com/dagim-mante/Clip-Sync/client/internal/api"
	"github.com/dagim-mante/Clip-Sync/client/internal/clipsapi"
	"github.com/dagim-mante/Clip-Sync/client/internal/history"
	"github.com/dagim-mante/Clip-Sync/client/internal/watcher"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

// started starts e and waits until the history is loaded and the watcher has
// taken its baseline (so later clipboard changes count as copies).
func started(t *testing.T, e *Engine) {
	t.Helper()
	e.Start(context.Background())
	eventually(t, "engine running", func() bool { return e.Status().State == StateSynced })
	time.Sleep(3 * fast().ClipboardInterval)
}

func TestCopyIsPushedAndAddedToHistory(t *testing.T) {
	api := &fakeAPI{}
	h := history.New(10)
	e, cb := newEngine(api, h, fast())
	started(t, e)
	defer stop(t, e)

	cb.SetText("hello from here")
	eventually(t, "push", func() bool { return len(api.pushed()) == 1 })
	eventually(t, "history has the pushed clip", func() bool {
		c := h.List()
		return len(c) == 1 && c[0].Content == "hello from here"
	})
}

func TestOwnWriteIsNotPushed(t *testing.T) {
	api := &fakeAPI{}
	e, cb := newEngine(api, history.New(10), fast())
	started(t, e)
	defer stop(t, e)

	if !e.WriteClipboard("used from the popup") {
		t.Fatal("write failed")
	}
	time.Sleep(10 * fast().ClipboardInterval)
	if got := api.pushed(); len(got) != 0 {
		t.Fatalf("our own write was pushed: %q", got)
	}
	// A real copy afterwards is still pushed.
	cb.SetText("a real copy")
	eventually(t, "real copy pushed", func() bool { return len(api.pushed()) == 1 })
}

func TestIneligibleTextIsNeverPushed(t *testing.T) {
	api := &fakeAPI{}
	e, cb := newEngine(api, history.New(10), fast())
	started(t, e)
	defer stop(t, e)

	for _, s := range []string{"", "  \n ", strings.Repeat("x", watcher.MaxBytes+1), "a\x00b", string([]byte{0xc3, 0x28})} {
		cb.SetText(s)
		time.Sleep(3 * fast().ClipboardInterval)
	}
	cb.SetText("fine")
	eventually(t, "the valid one", func() bool { return len(api.pushed()) >= 1 })
	time.Sleep(5 * fast().ClipboardInterval)
	if got := api.pushed(); len(got) != 1 || got[0] != "fine" {
		t.Fatalf("pushed %d items", len(got))
	}
}

func TestPauseBlocksPushesAndUnpauseDoesNotUpload(t *testing.T) {
	api := &fakeAPI{}
	e, cb := newEngine(api, history.New(10), fast())
	started(t, e)
	defer stop(t, e)

	e.SetPaused(true)
	if st := e.Status().State; st != StatePaused {
		t.Fatalf("state = %s", st)
	}
	callsBefore := len(api.calls())
	cb.SetText("copied while paused")
	time.Sleep(10 * fast().ClipboardInterval)
	time.Sleep(2 * fast().PollInterval)
	if n := len(api.calls()); n != callsBefore {
		t.Errorf("polled %d times while paused", n-callsBefore)
	}

	e.SetPaused(false)
	time.Sleep(10 * fast().ClipboardInterval)
	if got := api.pushed(); len(got) != 0 {
		t.Fatalf("pushed %q", got)
	}
	cb.SetText("after the pause")
	eventually(t, "push after un-pausing", func() bool { return len(api.pushed()) == 1 })
}

func TestPushRetriesNetworkErrorsAndDropsRejected(t *testing.T) {
	api := &fakeAPI{}
	var fails atomic.Int32
	api.pushFn = func(content string) (*protocol.Clip, error) {
		switch content {
		case "flaky":
			if fails.Add(1) <= 2 {
				return nil, &networkErr
			}
		case "too big for the server":
			return nil, &apipkg.Error{Status: http.StatusUnprocessableEntity, Code: "validation_failed"}
		}
		return nil, nil // default fake answer
	}
	e, cb := newEngine(api, history.New(10), fast())
	started(t, e)
	defer stop(t, e)

	cb.SetText("too big for the server")
	time.Sleep(5 * fast().ClipboardInterval)
	cb.SetText("flaky")
	eventually(t, "flaky pushed after retries", func() bool {
		p := api.pushed()
		return len(p) == 1 && p[0] == "flaky"
	})
	if fails.Load() != 3 {
		t.Errorf("attempts = %d, want 3", fails.Load())
	}
}

var networkErr = apipkg.NetworkError{Err: errors.New("connection refused")}

func TestSessionEndedDuringPushStopsEngine(t *testing.T) {
	api := &fakeAPI{}
	api.pushFn = func(string) (*protocol.Clip, error) { return nil, clipsapi.ErrSessionEnded }
	e, cb := newEngine(api, history.New(10), fast())
	started(t, e)

	cb.SetText("copy")
	eventually(t, "signed out", func() bool { return e.Status().State == StateSignedOut })
	n := len(api.calls())
	time.Sleep(3 * fast().PollInterval)
	if len(api.calls()) != n {
		t.Fatal("still polling after the session ended")
	}
	stop(t, e)
}

func TestOutboxDropsOldest(t *testing.T) {
	o := newOutbox(2)
	o.add("a")
	o.add("b")
	o.add("c")
	ctx := context.Background()
	first, _ := o.peek(ctx)
	o.pop(first)
	second, _ := o.peek(ctx)
	if first != "b" || second != "c" || o.dropped != 1 {
		t.Fatalf("got %q, %q, dropped %d", first, second, o.dropped)
	}
}

func remoteRound(api *fakeAPI, clips ...protocol.Clip) {
	var once atomic.Bool
	api.mu.Lock()
	api.syncFn = func(after int64, limit int) (*protocol.SyncResp, error) {
		if once.CompareAndSwap(false, true) {
			return &protocol.SyncResp{Clips: clips, Cursor: clips[len(clips)-1].Seq}, nil
		}
		return &protocol.SyncResp{Cursor: after}, nil
	}
	api.mu.Unlock()
}

func remote(id, content string, seq int64) protocol.Clip {
	return protocol.Clip{ID: id, DeviceID: "laptop", Content: content, Hash: watcher.Hash(content), Seq: seq, Kind: "text"}
}

func TestApplyRemoteWritesNewestRemoteClipWithoutPushingIt(t *testing.T) {
	api := &fakeAPI{hist: protocol.HistoryResp{Clips: []protocol.Clip{remote("old", "already here", 5)}, Cursor: 5}}
	e, cb := newEngine(api, history.New(10), fast())
	e.SetApplyRemote(true)
	started(t, e)
	defer stop(t, e)

	if text, writes := cb.get(); writes != 0 || text != "" {
		t.Fatalf("history was applied at start: %q", text)
	}
	remoteRound(api, remote("new", "from the laptop", 6))
	eventually(t, "applied", func() bool { text, _ := cb.get(); return text == "from the laptop" })
	time.Sleep(10 * fast().ClipboardInterval)
	if got := api.pushed(); len(got) != 0 {
		t.Fatalf("an applied remote clip was pushed back: %q", got)
	}
	// Re-reading it in the next rounds (overlap) does not write it again.
	time.Sleep(3 * fast().PollInterval)
	if _, writes := cb.get(); writes != 1 {
		t.Fatalf("clipboard written %d times", writes)
	}
}

func TestRemoteClipAlreadyOnClipboardIsNotWritten(t *testing.T) {
	api := &fakeAPI{}
	e, cb := newEngine(api, history.New(10), fast())
	e.SetApplyRemote(true)
	cb.text = "same text"
	started(t, e)
	defer stop(t, e)

	remoteRound(api, remote("r", "same text", 7))
	eventually(t, "clip in history", func() bool { return len(e.hist.List()) == 1 })
	time.Sleep(2 * fast().PollInterval)
	if _, writes := cb.get(); writes != 0 {
		t.Fatalf("clipboard written %d times for text it already had", writes)
	}
}

func TestApplyRemoteOffOrOwnClipsLeaveClipboardAlone(t *testing.T) {
	api := &fakeAPI{}
	e, cb := newEngine(api, history.New(10), fast())
	started(t, e)
	defer stop(t, e)

	remoteRound(api, remote("r", "remote text", 3)) // applyRemote is off
	eventually(t, "clip in history", func() bool { return len(e.hist.List()) == 1 })
	time.Sleep(2 * fast().PollInterval)
	if _, writes := cb.get(); writes != 0 {
		t.Fatalf("clipboard written with applyRemote off")
	}

	// Turning it on later doesn't apply what already arrived.
	e.SetApplyRemote(true)
	time.Sleep(3 * fast().PollInterval)
	if _, writes := cb.get(); writes != 0 {
		t.Fatalf("an old remote clip was applied after turning the setting on")
	}
}
