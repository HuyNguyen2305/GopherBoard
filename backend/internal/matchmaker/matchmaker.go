// Package matchmaker pairs strangers who are looking for a game. One goroutine
// owns the queues, and everything else talks to it over channels, so the
// queues need no lock.
package matchmaker

import (
	"context"
	"slices"
	"time"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// Entry is one person waiting for an opponent.
type Entry struct {
	UserID string
	Name   string
}

// Pair is two people matched for a game.
type Pair struct {
	Game engine.GameType
	A, B Entry
}

type join struct {
	game  engine.GameType
	entry Entry
}

// Matcher keeps a queue per game and calls onMatch for each pair it makes.
type Matcher struct {
	joins  chan join
	leaves chan string
	online func(userID string) bool
	match  func(Pair)
}

// New starts the matcher's goroutine, which runs until ctx is cancelled.
// online says whether a user still has a tab open: someone who closed the
// page while queued is dropped instead of being matched with a ghost.
// match runs in its own goroutine so a slow game creation never stalls the queues.
func New(ctx context.Context, online func(string) bool, match func(Pair)) *Matcher {
	m := &Matcher{joins: make(chan join), leaves: make(chan string), online: online, match: match}
	go m.run(ctx)
	return m
}

// Join puts a person in the queue for a game (leaving any queue they were in).
func (m *Matcher) Join(game engine.GameType, e Entry) {
	select {
	case m.joins <- join{game, e}:
	case <-timeout():
	}
}

// Leave takes a person out of every queue.
func (m *Matcher) Leave(userID string) {
	select {
	case m.leaves <- userID:
	case <-timeout():
	}
}

func (m *Matcher) run(ctx context.Context) {
	queues := map[engine.GameType][]Entry{}
	remove := func(id string) {
		for g, q := range queues {
			queues[g] = slices.DeleteFunc(q, func(e Entry) bool { return e.UserID == id })
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case id := <-m.leaves:
			remove(id)
		case j := <-m.joins:
			remove(j.entry.UserID)
			queues[j.game] = append(queues[j.game], j.entry)
			// Drop anyone who has gone away, then pair the two longest waiting.
			q := slices.DeleteFunc(queues[j.game], func(e Entry) bool { return !m.online(e.UserID) })
			for len(q) >= 2 {
				go m.match(Pair{Game: j.game, A: q[0], B: q[1]})
				q = q[2:]
			}
			queues[j.game] = q
		}
	}
}

// timeout bounds how long Join and Leave wait for the goroutine, which only
// matters if it has stopped (shutdown).
func timeout() <-chan time.Time { return time.After(2 * time.Second) }
