package ws

import "sync"

// Hub manages SSE subscribers grouped by chat room.
type Hub struct {
	mu   sync.RWMutex
	subs map[int64][]chan string // chatID → subscriber channels
}

func NewHub() *Hub {
	return &Hub{subs: make(map[int64][]chan string)}
}

func (h *Hub) Subscribe(chatID int64) chan string {
	ch := make(chan string, 16)
	h.mu.Lock()
	h.subs[chatID] = append(h.subs[chatID], ch)
	h.mu.Unlock()
	return ch
}

func (h *Hub) Unsubscribe(chatID int64, ch chan string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	list := h.subs[chatID]
	for i, c := range list {
		if c == ch {
			h.subs[chatID] = append(list[:i], list[i+1:]...)
			close(ch)
			return
		}
	}
}

// Publish sends a JSON-encoded payload to all subscribers of a chat room.
func (h *Hub) Publish(chatID int64, payload string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, ch := range h.subs[chatID] {
		select {
		case ch <- payload:
		default: // drop if buffer full; client will reconnect via SSE auto-retry
		}
	}
}
