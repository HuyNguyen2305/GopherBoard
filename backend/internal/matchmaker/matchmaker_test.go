package matchmaker

import (
	"context"
	"testing"
	"time"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

func collect(t *testing.T, online func(string) bool) (*Matcher, chan Pair) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	pairs := make(chan Pair, 8)
	return New(ctx, online, func(p Pair) { pairs <- p }), pairs
}

func always(string) bool { return true }

func TestTwoStrangersArePaired(t *testing.T) {
	m, pairs := collect(t, always)
	m.Join(engine.Chess, Entry{"a", "ann"})
	m.Join(engine.Checkers, Entry{"b", "bob"}) // a different game: no match
	select {
	case p := <-pairs:
		t.Fatalf("paired across games: %+v", p)
	case <-time.After(100 * time.Millisecond):
	}
	m.Join(engine.Chess, Entry{"c", "cy"})
	select {
	case p := <-pairs:
		if p.Game != engine.Chess || p.A.UserID != "a" || p.B.UserID != "c" {
			t.Fatalf("%+v", p)
		}
	case <-time.After(time.Second):
		t.Fatal("no match")
	}
}

func TestLeavingAndGoneUsersAreNotMatched(t *testing.T) {
	gone := map[string]bool{"b": true}
	m, pairs := collect(t, func(id string) bool { return !gone[id] })
	m.Join(engine.Chess, Entry{"a", "ann"})
	m.Leave("a")
	m.Join(engine.Chess, Entry{"b", "bob"}) // a left the queue
	m.Join(engine.Chess, Entry{"c", "cy"})  // b closed the page
	select {
	case p := <-pairs:
		t.Fatalf("matched someone who left: %+v", p)
	case <-time.After(150 * time.Millisecond):
	}
	m.Join(engine.Chess, Entry{"d", "di"})
	select {
	case p := <-pairs:
		if p.A.UserID != "c" || p.B.UserID != "d" {
			t.Fatalf("%+v", p)
		}
	case <-time.After(time.Second):
		t.Fatal("no match")
	}
}

// Many people joining at once must be paired exactly once each (run with -race).
func TestManyJoinConcurrently(t *testing.T) {
	m, pairs := collect(t, always)
	const n = 40
	for i := range n {
		go m.Join(engine.Checkers, Entry{UserID: string(rune('A' + i)), Name: "p"})
	}
	seen := map[string]int{}
	for range n / 2 {
		select {
		case p := <-pairs:
			seen[p.A.UserID]++
			seen[p.B.UserID]++
		case <-time.After(2 * time.Second):
			t.Fatalf("only %d players matched", len(seen))
		}
	}
	for id, c := range seen {
		if c != 1 {
			t.Fatalf("%s matched %d times", id, c)
		}
	}
}
