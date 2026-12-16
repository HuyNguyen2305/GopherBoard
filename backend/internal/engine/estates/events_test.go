package estates

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// replay applies events to a copy of prev the way the browser's director does. It knows only
// what the events say, so a change the engine forgot to record makes the replay differ.
func replay(prev State, evs []Event) State {
	s := prev
	s.Pos, s.Cash = append([]int(nil), prev.Pos...), append([]int(nil), prev.Cash...)
	s.Jail, s.Out = append([]int(nil), prev.Jail...), append([]bool(nil), prev.Out...)
	s.Owner, s.Houses = append([]int(nil), prev.Owner...), append([]int(nil), prev.Houses...)
	s.Mort = append([]bool(nil), prev.Mort...)
	s.JailCards = append([]int(nil), prev.JailCards...)
	if prev.Auction != nil {
		a := *prev.Auction
		a.In = slices.Clone(a.In)
		s.Auction = &a
	}
	for _, e := range evs {
		switch e.Kind {
		case "roll":
			s.Dice = e.Dice
		case "move":
			s.Pos[e.P] = e.To
		case "collect":
			s.Cash[e.P] += e.Amount
		case "pay":
			s.Cash[e.P] -= e.Amount
			if e.To >= 0 {
				s.Cash[e.To] += e.Amount
			}
		case "buy":
			s.Owner[e.Sq], s.Cash[e.P] = e.P, s.Cash[e.P]-e.Amount
		case "build":
			s.Houses[e.Sq]++
			s.Cash[e.P] -= e.Amount
		case "sell":
			s.Houses[e.Sq]--
			s.Cash[e.P] += e.Amount
		case "mortgage":
			s.Mort[e.Sq] = true
			s.Cash[e.P] += e.Amount
		case "unmortgage":
			s.Mort[e.Sq] = false
			s.Cash[e.P] -= e.Amount
		case "jail":
			s.Pos[e.P], s.Jail[e.P] = jailSquare, 1
		case "jailtry":
			s.Jail[e.P]++
		case "free":
			s.Jail[e.P] = 0
			if e.Why == "card" {
				s.JailCards[e.P]--
			}
		case "auction":
			in := make([]bool, len(s.Seats))
			for p := range in {
				in[p] = !s.Out[p]
			}
			s.Auction = &Auction{Sq: e.Sq, Leader: -1, In: in}
		case "bidder":
			s.Auction.Turn = e.P
		case "bid":
			s.Auction.Bid, s.Auction.Leader = e.Amount, e.P
		case "fold":
			s.Auction.In[e.P] = false
		case "auctionend":
			s.Auction = nil
		case "keepcard":
			s.JailCards[e.P]++
		case "bankrupt":
			s.Out[e.P] = true
			s.JailCards[e.P] = 0
			for sq, o := range s.Owner {
				if o != e.P {
					continue
				}
				s.Houses[sq] = 0
				if e.To >= 0 {
					s.Owner[sq] = e.To
				} else {
					s.Owner[sq], s.Mort[sq] = -1, false
				}
			}
		case "turn":
			s.Turn = e.P
		}
	}
	return s
}

func newEvents(s *State, since int) []Event {
	var out []Event
	for _, e := range s.Log {
		if e.Seq > since {
			out = append(out, e)
		}
	}
	return out
}

// Every change to the position must be in the log: replaying a move's events on the old
// position gives the new one, over whole games.
func TestEventsReplayToTheSameState(t *testing.T) {
	e := New()
	auctions, sold := 0, 0 // the games must really include auctions, or the replay of them proves nothing
	for g := 0; g < 30; g++ {
		pos := e.StartPositionFor(seatOrder[:2+g%3])
		for n := 0; n < 20000; n++ {
			if st, _ := e.Status(pos); st != engine.StatusOngoing {
				break
			}
			res, err := e.BestMove(context.Background(), pos)
			if err != nil {
				t.Fatal(err)
			}
			prev, _ := parse(pos)
			if pos, err = e.Apply(pos, res.Move); err != nil {
				t.Fatal(err)
			}
			next, _ := parse(pos)
			evs := newEvents(next, prev.Seq)
			for _, ev := range evs {
				if ev.Kind == "auction" {
					auctions++
				}
				if ev.Kind == "buy" && ev.Why == "auction" {
					sold++
				}
			}
			if len(evs) > 0 && (evs[0].Seq != prev.Seq+1 || evs[len(evs)-1].Seq != next.Seq) || len(evs) == 0 && next.Seq != prev.Seq { // "pass" can change nothing
				t.Fatalf("game %d move %s: events do not run on from seq %d: %+v", g, res.Move, prev.Seq, evs)
			}
			got := replay(*prev, evs)
			if !reflect.DeepEqual(got.Pos, next.Pos) || !reflect.DeepEqual(got.Cash, next.Cash) ||
				!reflect.DeepEqual(got.Owner, next.Owner) || !reflect.DeepEqual(got.Houses, next.Houses) ||
				!reflect.DeepEqual(got.Mort, next.Mort) || !reflect.DeepEqual(got.Jail, next.Jail) ||
				!reflect.DeepEqual(got.Out, next.Out) || !reflect.DeepEqual(got.JailCards, next.JailCards) || !reflect.DeepEqual(got.Auction, next.Auction) || got.Turn != next.Turn || got.Dice != next.Dice {
				t.Fatalf("game %d move %s: replay differs\nevents %+v\nreplay %+v\nserver %+v", g, res.Move, evs, got, *next)
			}
		}
	}
	if auctions == 0 || sold == 0 {
		t.Fatalf("AI games held %d auctions and sold %d properties at auction", auctions, sold)
	}
}

func TestLogIsCappedAt40(t *testing.T) {
	s := game(2)
	for i := 0; i < 100; i++ {
		s.emit(Event{Kind: "turn"})
	}
	if len(s.Log) != 40 || s.Log[39].Seq != 100 || s.Log[0].Seq != 61 || s.Seq != 100 {
		t.Fatalf("log %d long, first %d last %d, seq %d", len(s.Log), s.Log[0].Seq, s.Log[39].Seq, s.Seq)
	}
}

func TestOldPositionWithoutLogLoads(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal([]byte(New().StartPosition()), &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "log")
	delete(m, "seq")
	b, _ := json.Marshal(m)
	s, err := parse(string(b))
	if err != nil || s.Seq != 0 || len(s.Log) != 0 {
		t.Fatalf("old position: %v %+v", err, s)
	}
	if err := s.apply("roll"); err != nil || s.Seq == 0 {
		t.Fatalf("an old game must play on and start logging: %v seq %d", err, s.Seq)
	}
}

func TestRentEventNamesPayerPayeeAndSquare(t *testing.T) {
	s := game(2)
	own(s, 1, 3)
	rig(t, s, 1, 2) // 0 + 3 = Slice Street
	do(t, s, "roll")
	var pay *Event
	for i := range s.Log {
		if s.Log[i].Kind == "pay" {
			pay = &s.Log[i]
		}
	}
	if pay == nil || pay.P != 0 || pay.To != 1 || pay.Amount != 4 || !strings.Contains(pay.Why, "Slice Street") {
		t.Fatalf("rent event: %+v", pay)
	}
}

// TestWriteFixture writes a recorded game for the browser's director test. Skipped unless
// ESTATES_FIXTURE names a file: ESTATES_FIXTURE=../../../../frontend/src/estates.fixture.json go test -run WriteFixture
func TestWriteFixture(t *testing.T) {
	path := os.Getenv("ESTATES_FIXTURE")
	if path == "" {
		t.Skip("set ESTATES_FIXTURE to write the fixture")
	}
	e := New()
	pos := e.StartPositionFor(seatOrder[:3])
	s0, _ := parse(pos)
	type step struct {
		Events []Event        `json:"events"`
		After  map[string]any `json:"after"`
	}
	out := struct {
		Start map[string]any `json:"start"`
		Steps []step         `json:"steps"`
	}{Start: view(s0)}
	kinds := map[string]bool{}
	for n := 0; n < 600 && (len(kinds) < 9 || n < 150 || !kinds["bid"]); n++ {
		if st, _ := e.Status(pos); st != engine.StatusOngoing {
			break
		}
		res, _ := e.BestMove(context.Background(), pos)
		prev, _ := parse(pos)
		pos, _ = e.Apply(pos, res.Move)
		next, _ := parse(pos)
		evs := newEvents(next, prev.Seq)
		for _, ev := range evs {
			kinds[ev.Kind] = true
		}
		out.Steps = append(out.Steps, step{evs, view(next)})
	}
	b, _ := json.Marshal(out)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d steps, kinds %v", len(out.Steps), kinds)
}

// view keeps what the director shows, so the fixture stays small.
func view(s *State) map[string]any {
	return map[string]any{"pos": s.Pos, "cash": s.Cash, "owner": s.Owner, "houses": s.Houses, "mort": s.Mort,
		"jail": s.Jail, "out": s.Out, "turn": s.Turn, "dice": s.Dice, "flow": s.Flow, "jailcards": s.JailCards, "auction": s.Auction}
}
