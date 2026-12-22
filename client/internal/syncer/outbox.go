package syncer

import (
	"context"
	"sync"
)

// outbox is a bounded FIFO of texts waiting to be pushed. When full, the
// oldest entry is dropped: the newest copies matter most.
type outbox struct {
	max    int
	signal chan struct{} // buffered(1): "there may be items"

	mu      sync.Mutex
	items   []string
	dropped int
}

func newOutbox(max int) *outbox {
	return &outbox{max: max, signal: make(chan struct{}, 1)}
}

func (o *outbox) add(text string) {
	o.mu.Lock()
	if len(o.items) >= o.max {
		o.items = o.items[1:]
		o.dropped++
	}
	o.items = append(o.items, text)
	o.mu.Unlock()
	select {
	case o.signal <- struct{}{}:
	default:
	}
}

// peek waits for the oldest item without removing it (it is removed with pop
// once pushed or given up on). ok is false when ctx ends.
func (o *outbox) peek(ctx context.Context) (string, bool) {
	for {
		o.mu.Lock()
		if len(o.items) > 0 {
			text := o.items[0]
			o.mu.Unlock()
			return text, true
		}
		o.mu.Unlock()
		select {
		case <-ctx.Done():
			return "", false
		case <-o.signal:
		}
	}
}

// pop removes the oldest item if it is still text (a drop or clear may have
// removed it meanwhile).
func (o *outbox) pop(text string) {
	o.mu.Lock()
	if len(o.items) > 0 && o.items[0] == text {
		o.items = o.items[1:]
	}
	o.mu.Unlock()
}

// clear drops everything and returns how many items were dropped.
func (o *outbox) clear() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	n := len(o.items)
	o.items = nil
	return n
}

func (o *outbox) len() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.items)
}
