package dominoes

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// every tile of the set must be somewhere (line, a hand or the boneyard), once.
func checkTiles(t *testing.T, pos string) {
	t.Helper()
	s, err := parse(pos)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[tile]int{}
	norm := func(x tile) tile { return tile{min(x.a, x.b), max(x.a, x.b)} }
	for _, x := range s.line {
		seen[norm(x)]++
	}
	for _, x := range s.yard {
		seen[norm(x)]++
	}
	for _, h := range s.hands {
		for _, x := range h {
			seen[norm(x)]++
		}
	}
	if len(seen) != 28 {
		t.Fatalf("%d distinct tiles, want 28: %s", len(seen), pos)
	}
	for x, n := range seen {
		if n != 1 {
			t.Fatalf("tile %v appears %d times: %s", x, n, pos)
		}
	}
}

func TestDealSizes(t *testing.T) {
	for seats, want := range map[int]int{2: 7, 3: 5, 4: 5} {
		s := deal(seatOrder[:seats])
		for _, h := range s.hands {
			if len(h) != want {
				t.Errorf("%d seats: hand of %d, want %d", seats, len(h), want)
			}
		}
		checkTiles(t, s.String())
	}
}

func TestPlayOrientsTiles(t *testing.T) {
	s, err := parse("dom1;red,blue;0;34;12 25/66;-;0")
	if err != nil {
		t.Fatal(err)
	}
	// the line is 3|4; red holds 1-2 and 2-5, neither fits, and the boneyard is empty.
	if !slices.Equal(s.legal(), []string{passMove}) {
		t.Fatalf("legal = %v", s.legal())
	}
	s, _ = parse("dom1;red,blue;0;34;24 15/66;-;0")
	if !slices.Equal(s.legal(), []string{"2-4@R"}) {
		t.Fatalf("legal = %v", s.legal())
	}
	if err := s.apply("2-4@R"); err != nil {
		t.Fatal(err)
	}
	if got := tilesString(s.line); got != "34 42" { // the 4 meets the 4, the 2 is the new right end
		t.Fatalf("line = %s", got)
	}
	// on the left end (3) the tile's 3 goes inside, so 3-5 shows its 5.
	s, _ = parse("dom1;red,blue;0;34;35 15/66;-;0")
	if err := s.apply("3-5@L"); err != nil {
		t.Fatal(err)
	}
	if got := tilesString(s.line); got != "53 34" {
		t.Fatalf("line = %s", got)
	}
}

func TestDrawPassAndIllegal(t *testing.T) {
	s, _ := parse("dom1;red,blue;0;34;12/66;55;0")
	if !slices.Equal(s.legal(), []string{drawMove}) {
		t.Fatalf("legal = %v", s.legal())
	}
	if err := s.apply(drawMove); err != nil || len(s.hands[0]) != 2 || s.turn != 0 || len(s.yard) != 0 {
		t.Fatalf("after draw: err=%v hand=%v turn=%d", err, s.hands[0], s.turn)
	}
	if !slices.Equal(s.legal(), []string{passMove}) {
		t.Fatalf("empty boneyard: legal = %v", s.legal())
	}
	if err := s.apply("1-2@L"); !errors.Is(err, engine.ErrIllegalMove) {
		t.Fatalf("playing a tile that does not fit: %v", err)
	}
	if err := s.apply(passMove); err != nil || s.turn != 1 || s.passes != 1 {
		t.Fatalf("after pass: err=%v turn=%d passes=%d", err, s.turn, s.passes)
	}
}

func TestEnds(t *testing.T) {
	e := New()
	win, _ := e.Apply("dom1;red,blue;0;34;24/66 11;-;0", "2-4@R")
	if st, _ := e.Status(win); st != "red_won" {
		t.Fatalf("emptying the hand: %s", st)
	}
	// blocked: both passed with an empty boneyard; red has 1 pip, blue 12.
	if st, _ := e.Status("dom1;red,blue;0;34;01/66;-;2"); st != "red_won" {
		t.Fatalf("blocked, fewer pips: %s", st)
	}
	if st, _ := e.Status("dom1;red,blue;0;34;22/13;-;2"); st != engine.StatusDraw {
		t.Fatalf("blocked, equal pips: %s", st)
	}
	if st, _ := e.Status("dom1;red,blue;0;34;22/13;-;1"); st != engine.StatusOngoing {
		t.Fatalf("one pass only: %s", st)
	}
}

func TestSeats(t *testing.T) {
	got, err := New().Seats(engine.Yellow, 2)
	if err != nil || !slices.Equal(got, []engine.Color{engine.Yellow, engine.Green, engine.Red}) {
		t.Fatalf("seats = %v, %v", got, err)
	}
	if _, err := New().Seats(engine.White, 1); err == nil {
		t.Fatal("white is not a dominoes colour")
	}
}

// Random games of 2 to 4 players always end, and never lose or copy a tile.
func TestRandomGamesFinish(t *testing.T) {
	e := New()
	for seats := 2; seats <= 4; seats++ {
		for range 200 {
			pos := e.StartPositionFor(seatOrder[:seats])
			for n := 0; ; n++ {
				checkTiles(t, pos)
				if st, _ := e.Status(pos); st != engine.StatusOngoing {
					break
				}
				if n > 400 {
					t.Fatalf("game did not end: %s", pos)
				}
				res, err := e.BestMove(context.Background(), pos)
				if err != nil {
					t.Fatal(err)
				}
				if pos, err = e.Apply(pos, res.Move); err != nil {
					t.Fatalf("AI played %s: %v", res.Move, err)
				}
			}
		}
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	for _, p := range []string{"", "dom1;red", "dom1;red,blue;9;-;-/-;-;0", "dom1;red,blue;0;77;-/-;-;0", strings.Repeat("x;", 6)} {
		if _, err := parse(p); err == nil {
			t.Errorf("parse(%q) succeeded", p)
		}
	}
}

// A seat sees only its own tiles: no tile of another hand or of the boneyard
// may appear in anything View returns.
func TestViewHidesOtherHands(t *testing.T) {
	e := New()
	for seats := 2; seats <= 4; seats++ {
		pos := e.StartPositionFor(seatOrder[:seats])
		s, _ := parse(pos)
		for i, me := range s.colors {
			v := e.View(pos, me)
			if _, err := parse(v); err == nil {
				t.Fatal("a redacted position must not parse as a real one")
			}
			f := strings.Split(v, ";")
			if f[5] != "#"+strconv.Itoa(len(s.yard)) {
				t.Fatalf("boneyard not hidden: %s", v)
			}
			for j, h := range strings.Split(f[4], "/") {
				if (j == i) != !strings.HasPrefix(h, "#") {
					t.Fatalf("seat %d sees hand %d as %q", i, j, h)
				}
			}
		}
		for _, h := range strings.Split(strings.Split(e.View(pos, ""), ";")[4], "/") {
			if !strings.HasPrefix(h, "#") {
				t.Fatalf("a spectator saw a hand: %s", h)
			}
		}
	}
	if e.View("garbage", engine.Red) != "" {
		t.Fatal("unparsable positions must not pass through")
	}
}

// The score would be stored on the public move record, so it must carry nothing.
func TestBestMoveReportsNoScore(t *testing.T) {
	e := New()
	res, err := e.BestMove(context.Background(), e.StartPositionFor(seatOrder[:2]))
	if err != nil || res.Score != 0 {
		t.Fatalf("score = %d, err = %v", res.Score, err)
	}
}
