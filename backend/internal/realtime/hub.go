package realtime

import "sync"

// subscriberBuffer is how many events a connection may fall behind before
// it's dropped.
const subscriberBuffer = 16

// hub holds the open connections on this process, several per user (one per
// tab), and fans events out to them. Every broker reuses it.
type hub struct {
	mu   sync.Mutex
	subs map[int64]map[chan Event]struct{}
}

func newHub() *hub {
	return &hub{subs: make(map[int64]map[chan Event]struct{})}
}

// subscribe registers a connection for userID. Call unsubscribe when the
// connection ends; it's safe to call more than once.
func (h *hub) subscribe(userID int64) (events <-chan Event, unsubscribe func()) {
	ch := make(chan Event, subscriberBuffer)
	h.mu.Lock()
	if h.subs[userID] == nil {
		h.subs[userID] = make(map[chan Event]struct{})
	}
	h.subs[userID][ch] = struct{}{}
	h.mu.Unlock()

	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.removeLocked(userID, ch)
	}
}

// deliver hands ev to every connection of ev.UserID on this process without
// blocking. A connection whose buffer is full is removed and its channel
// closed: its handler returns, the browser reconnects and refetches, and one
// stuck client never stalls everyone else's events.
func (h *hub) deliver(ev Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[ev.UserID] {
		select {
		case ch <- ev:
		default:
			h.removeLocked(ev.UserID, ch)
		}
	}
}

// removeLocked closes ch exactly once: only the call that finds it still
// registered closes it.
func (h *hub) removeLocked(userID int64, ch chan Event) {
	set := h.subs[userID]
	if _, ok := set[ch]; !ok {
		return
	}
	delete(set, ch)
	if len(set) == 0 {
		delete(h.subs, userID)
	}
	close(ch)
}
