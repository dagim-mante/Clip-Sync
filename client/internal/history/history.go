// Package history keeps the clipboard history in memory, newest first.
// Clip text is never written to disk: it lives here and in the server only.
package history

import (
	"sort"
	"sync"

	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

// DefaultMax is how many clips are kept; the server's history returns 100.
const DefaultMax = 200

// Store is an ordered list of clips (by Seq, descending), keyed by id.
// It is safe for concurrent use. The change callback runs outside the lock.
type Store struct {
	max int

	mu       sync.Mutex
	clips    []protocol.Clip // sorted by Seq desc
	onChange func()
}

func New(max int) *Store {
	if max <= 0 {
		max = DefaultMax
	}
	return &Store{max: max}
}

// OnChange sets the function called after every change. One callback only.
func (s *Store) OnChange(fn func()) {
	s.mu.Lock()
	s.onChange = fn
	s.mu.Unlock()
}

// Upsert adds clips or replaces the stored copy of a clip with the same id.
// A stored copy with a higher Seq wins over an older incoming one, so late or
// repeated server pages can't roll a clip back. A clip with the same hash
// under another id replaces that entry (the same text is one clip).
// Tombstones (DeleteAt set) are not stored: use Remove for those.
func (s *Store) Upsert(clips ...protocol.Clip) bool {
	s.mu.Lock()
	changed := false
	for _, c := range clips {
		if c.DeleteAt != nil || c.ID == "" {
			continue
		}
		if s.upsertLocked(c) {
			changed = true
		}
	}
	if changed {
		s.sortAndTrimLocked()
	}
	return s.finish(changed)
}

func (s *Store) upsertLocked(c protocol.Clip) bool {
	for i, old := range s.clips {
		if old.ID == c.ID {
			if c.Seq < old.Seq || c == old {
				return false
			}
			s.clips[i] = c
			return true
		}
	}
	// New id: drop an entry holding the same text under another id.
	if c.Hash != "" {
		for i, old := range s.clips {
			if old.Hash == c.Hash {
				if old.Seq > c.Seq {
					return false
				}
				s.clips = append(s.clips[:i], s.clips[i+1:]...)
				break
			}
		}
	}
	s.clips = append(s.clips, c)
	return true
}

func (s *Store) sortAndTrimLocked() {
	sort.SliceStable(s.clips, func(i, j int) bool { return s.clips[i].Seq > s.clips[j].Seq })
	if len(s.clips) > s.max {
		s.clips = s.clips[:s.max]
	}
}

// Remove deletes clips by id.
func (s *Store) Remove(ids ...string) bool {
	s.mu.Lock()
	changed := false
	for _, id := range ids {
		for i, c := range s.clips {
			if c.ID == id {
				s.clips = append(s.clips[:i], s.clips[i+1:]...)
				changed = true
				break
			}
		}
	}
	return s.finish(changed)
}

// Replace swaps the whole list (the initial history from the server).
func (s *Store) Replace(clips []protocol.Clip) {
	s.mu.Lock()
	s.clips = s.clips[:0]
	for _, c := range clips {
		if c.DeleteAt == nil && c.ID != "" {
			s.upsertLocked(c)
		}
	}
	s.sortAndTrimLocked()
	s.finish(true)
}

// Clear forgets everything (sign-out).
func (s *Store) Clear() {
	s.mu.Lock()
	changed := len(s.clips) > 0
	s.clips = nil
	s.finish(changed)
}

// List returns a copy, newest first.
func (s *Store) List() []protocol.Clip {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]protocol.Clip(nil), s.clips...)
}

// Get returns the clip with the given id.
func (s *Store) Get(id string) (protocol.Clip, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.clips {
		if c.ID == id {
			return c, true
		}
	}
	return protocol.Clip{}, false
}

// finish unlocks and, if something changed, calls the change callback.
func (s *Store) finish(changed bool) bool {
	cb := s.onChange
	s.mu.Unlock()
	if changed && cb != nil {
		cb()
	}
	return changed
}
