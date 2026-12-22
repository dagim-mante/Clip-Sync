package watcher

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeClipboard struct {
	mu   sync.Mutex
	text string
	ok   bool
}

func (f *fakeClipboard) Text() (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.text, f.ok
}

func (f *fakeClipboard) set(s string) {
	f.mu.Lock()
	f.text, f.ok = s, true
	f.mu.Unlock()
}

type recorder struct {
	mu  sync.Mutex
	got []string
}

func (r *recorder) add(s string) { r.mu.Lock(); r.got = append(r.got, s); r.mu.Unlock() }
func (r *recorder) list() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.got...)
}

func setup(initial string) (*fakeClipboard, *recorder, *Watcher) {
	cb := &fakeClipboard{text: initial, ok: true}
	rec := &recorder{}
	w := New(cb, time.Millisecond, rec.add)
	w.Check() // baseline
	return cb, rec, w
}

func TestBaselineAndNewCopies(t *testing.T) {
	cb, rec, w := setup("copied before sign-in")
	w.Check()
	cb.set("one")
	w.Check()
	w.Check() // unchanged
	cb.set("two")
	w.Check()
	if got := rec.list(); len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("reported %q", got)
	}
}

func TestOurWriteIsNotReported(t *testing.T) {
	cb, rec, w := setup("start")
	w.MarkWritten("from another device")
	cb.set("from another device")
	w.Check()
	if got := rec.list(); len(got) != 0 {
		t.Fatalf("our own write was reported: %q", got)
	}
	// After the user copies something else, copying our text again counts.
	cb.set("something else")
	w.Check()
	cb.set("from another device")
	w.Check()
	if got := rec.list(); len(got) != 2 || got[1] != "from another device" {
		t.Fatalf("reported %q", got)
	}
}

func TestIneligibleTextIsNeverReported(t *testing.T) {
	cb, rec, w := setup("start")
	for _, s := range []string{
		"",
		"   \n\t",
		strings.Repeat("x", MaxBytes+1),
		"bad\x00byte",
		string([]byte{0xff, 0xfe, 'a'}),
	} {
		cb.set(s)
		w.Check()
	}
	cb.set(strings.Repeat("y", MaxBytes)) // exactly at the limit is fine
	w.Check()
	if got := rec.list(); len(got) != 1 || len(got[0]) != MaxBytes {
		t.Fatalf("reported %d items", len(got))
	}
}

func TestPauseSkipsAndUnpauseDoesNotUpload(t *testing.T) {
	cb, rec, w := setup("start")
	w.SetPaused(true)
	cb.set("copied while paused")
	w.Check()
	w.SetPaused(false)
	w.Check() // still the same text: not uploaded after un-pausing
	if got := rec.list(); len(got) != 0 {
		t.Fatalf("reported %q", got)
	}
	cb.set("after pause")
	w.Check()
	if got := rec.list(); len(got) != 1 || got[0] != "after pause" {
		t.Fatalf("reported %q", got)
	}
}

func TestFailedReadIsRetried(t *testing.T) {
	cb, rec, w := setup("start")
	cb.mu.Lock()
	cb.text, cb.ok = "new", false
	cb.mu.Unlock()
	w.Check()
	cb.set("new")
	w.Check()
	if got := rec.list(); len(got) != 1 {
		t.Fatalf("reported %q", got)
	}
}

func TestRunStopsWithContext(t *testing.T) {
	cb := &fakeClipboard{text: "a", ok: true}
	rec := &recorder{}
	w := New(cb, time.Millisecond, rec.add)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()
	time.Sleep(5 * time.Millisecond)
	cb.set("b")
	deadline := time.Now().Add(time.Second)
	for len(rec.list()) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return")
	}
	if got := rec.list(); len(got) != 1 || got[0] != "b" {
		t.Fatalf("reported %q", got)
	}
}
