package game

import (
	"sync"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

// Hub fans game updates out to WebSocket subscribers. Each subscriber gets
// its own buffered channel; Publish never blocks, so one slow browser cannot
// stall the AI goroutine that is publishing.
type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan any]struct{}
}

func NewHub() *Hub { return &Hub{subs: map[string]map[chan any]struct{}{}} }

// Subscribe returns a channel of updates for one game and a function that
// unsubscribes and closes the channel.
func (h *Hub) Subscribe(gameID string) (<-chan any, func()) {
	ch := make(chan any, 8)
	h.mu.Lock()
	if h.subs[gameID] == nil {
		h.subs[gameID] = map[chan any]struct{}{}
	}
	h.subs[gameID][ch] = struct{}{}
	h.mu.Unlock()

	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subs[gameID], ch)
			if len(h.subs[gameID]) == 0 {
				delete(h.subs, gameID)
			}
			h.mu.Unlock()
			close(ch)
		})
	}
}

// Thinking is what the AI has scored so far for one position. It carries the
// raw Position to every subscriber, so only games without hidden information
// (not engine.Private) may be scored this way. Each message
// carries the whole shortlist, so a dropped one is repaired by the next.
type Thinking struct {
	Position   string             `json:"position"`
	Total      int                `json:"total"`      // replies it will score
	Candidates []engine.Candidate `json:"candidates"` // best first
}

// Publish sends g to every subscriber of its game. Full channels are skipped:
// the next update carries the whole state anyway.
func (h *Hub) Publish(g *store.Game) { h.send(g.ID, func() any { return g.Clone() }) }

// PublishThinking sends the AI's progress to every subscriber of the game.
func (h *Hub) PublishThinking(id string, t Thinking) {
	h.send(id, func() any { return t })
}

func (h *Hub) send(id string, msg func() any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[id] {
		select {
		case ch <- msg():
		default:
		}
	}
}
