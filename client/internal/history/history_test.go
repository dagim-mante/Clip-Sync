package history

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

func clip(id, hash string, seq int64) protocol.Clip {
	return protocol.Clip{ID: id, Hash: hash, Seq: seq, Content: "text " + id, Kind: "text"}
}

func ids(clips []protocol.Clip) []string {
	out := make([]string, len(clips))
	for i, c := range clips {
		out[i] = c.ID
	}
	return out
}

func equal(t *testing.T, got []protocol.Clip, want ...string) {
	t.Helper()
	g := ids(got)
	if len(g) != len(want) {
		t.Fatalf("got %v, want %v", g, want)
	}
	for i := range g {
		if g[i] != want[i] {
			t.Fatalf("got %v, want %v", g, want)
		}
	}
}

func TestUpsertOrdersBySeqDesc(t *testing.T) {
	s := New(10)
	s.Upsert(clip("a", "ha", 1), clip("c", "hc", 3), clip("b", "hb", 2))
	equal(t, s.List(), "c", "b", "a")
}

func TestBumpedClipMovesToTop(t *testing.T) {
	s := New(10)
	s.Upsert(clip("a", "ha", 1), clip("b", "hb", 2))
	s.Upsert(clip("a", "ha", 5)) // same text copied again: new seq
	equal(t, s.List(), "a", "b")
}

func TestOlderCopyDoesNotRollBack(t *testing.T) {
	s := New(10)
	s.Upsert(clip("a", "ha", 5), clip("b", "hb", 4))
	if s.Upsert(clip("a", "ha", 1)) {
		t.Fatal("an older copy reported a change")
	}
	equal(t, s.List(), "a", "b")
}

func TestSameHashNewIDReplaces(t *testing.T) {
	s := New(10)
	s.Upsert(clip("a", "same", 1))
	s.Upsert(clip("z", "same", 2))
	equal(t, s.List(), "z")
}

func TestTombstonesAreNotStoredAndRemoveWorks(t *testing.T) {
	s := New(10)
	dead := clip("x", "hx", 9)
	now := time.Now()
	dead.DeleteAt = &now
	s.Upsert(clip("a", "ha", 1), dead)
	equal(t, s.List(), "a")
	s.Remove("a")
	equal(t, s.List())
}

func TestTrimKeepsNewest(t *testing.T) {
	s := New(2)
	s.Upsert(clip("a", "ha", 1), clip("b", "hb", 2), clip("c", "hc", 3))
	equal(t, s.List(), "c", "b")
}

func TestChangeNotifications(t *testing.T) {
	s := New(10)
	var n atomic.Int32
	s.OnChange(func() { n.Add(1) })
	s.Upsert(clip("a", "ha", 1))
	s.Upsert(clip("a", "ha", 1)) // identical: no change
	s.Remove("missing")          // nothing removed: no change
	s.Remove("a")
	s.Clear() // already empty: no change
	if got := n.Load(); got != 2 {
		t.Fatalf("notifications = %d, want 2", got)
	}
}

func TestReplaceAndListIsACopy(t *testing.T) {
	s := New(10)
	s.Upsert(clip("old", "ho", 1))
	s.Replace([]protocol.Clip{clip("a", "ha", 1), clip("b", "hb", 2)})
	got := s.List()
	equal(t, got, "b", "a")
	got[0].Content = "changed"
	if c, _ := s.Get("b"); c.Content == "changed" {
		t.Fatal("List returned the internal slice")
	}
}
