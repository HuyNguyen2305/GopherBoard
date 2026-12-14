package parcheesi

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// pos builds a two-player (red, yellow) position for the side `turn` (0 = red).
func pos(t *testing.T, turn int, red, yellow [4]int, pending ...int) *state {
	t.Helper()
	return &state{
		colors:  []engine.Color{engine.Red, engine.Yellow},
		turn:    turn,
		pawns:   [][4]int{red, yellow},
		pending: pending,
		roll:    []int{1, 1},
		rng:     1,
	}
}

func TestPositionRoundTrips(t *testing.T) {
	p := New().StartPosition()
	s, err := parse(p)
	if err != nil || s.String() != p {
		t.Fatalf("round trip: %v\n%s\n%v", err, p, s)
	}
}

func TestEnterNeedsAFive(t *testing.T) {
	s := pos(t, 0, [4]int{nest, nest, nest, nest}, [4]int{nest, nest, nest, nest}, 3, 4)
	if got := s.legal(); !slices.Equal(got, []string{"pass"}) {
		t.Fatalf("3,4 cannot enter, got %v", got)
	}
	s.pending = []int{5, 2}
	if got := s.legal(); !slices.Equal(got, []string{"0/5"}) {
		t.Fatalf("a 5 enters one pawn, got %v", got)
	}
	s.pending = []int{1, 4}
	if got := s.legal(); !slices.Equal(got, []string{"0/1+4"}) {
		t.Fatalf("1+4 enters with both dice, got %v", got)
	}
	if err := s.play("0/1+4"); err != nil || s.pawns[0][0] != 0 || len(s.pending) != 0 {
		t.Fatalf("after entering: %v %v %v", err, s.pawns[0], s.pending)
	}
}

func TestBlockadeStopsEveryone(t *testing.T) {
	// Yellow's two pawns share ring square entry(red)+10; red's pawn at p=8 cannot pass.
	y := armOf(engine.Yellow)
	sq := (entryAbs(0) + 10) % ringSize
	py := (sq - entryAbs(y) + ringSize) % ringSize
	s := pos(t, 0, [4]int{8, nest, nest, nest}, [4]int{py, py, nest, nest}, 1, 3)
	got := s.legal()
	if !slices.Equal(got, []string{"0/1"}) { // 1 lands on p=9; 3 would pass the blockade at p=10
		t.Fatalf("got %v", got)
	}
}

func TestBopSendsHomeAndPaysTwenty(t *testing.T) {
	y := armOf(engine.Yellow)
	sq := (entryAbs(0) + 10) % ringSize // not a safety square (offsets 0, 7, 12)
	if isSafe(sq) {
		t.Fatal("test square should not be safe")
	}
	py := (sq - entryAbs(y) + ringSize) % ringSize
	s := pos(t, 0, [4]int{6, nest, nest, nest}, [4]int{py, nest, nest, nest}, 4, 2)
	if err := s.play("0/4"); err != nil {
		t.Fatal(err)
	}
	if s.pawns[1][0] != nest || !slices.Contains(s.pending, bopBonus) {
		t.Fatalf("yellow %v pending %v", s.pawns[1], s.pending)
	}
}

func TestSafetySquareCannotBeBopped(t *testing.T) {
	y := armOf(engine.Yellow)
	sq := (entryAbs(0) + 7) % ringSize // safe
	py := (sq - entryAbs(y) + ringSize) % ringSize
	s := pos(t, 0, [4]int{3, nest, nest, nest}, [4]int{py, nest, nest, nest}, 4)
	if got := s.moves(); len(got) != 0 {
		t.Fatalf("red may not land on yellow's safety square, got %v", got)
	}
}

func TestEnteringBopsOnTheEntrySquare(t *testing.T) {
	y := armOf(engine.Yellow)
	py := (entryAbs(0) - entryAbs(y) + ringSize) % ringSize // yellow sits on red's entry square
	s := pos(t, 0, [4]int{nest, nest, nest, nest}, [4]int{py, nest, nest, nest}, 5)
	if err := s.play("0/5"); err != nil || s.pawns[1][0] != nest || s.pawns[0][0] != 0 {
		t.Fatalf("%v red %v yellow %v", err, s.pawns[0], s.pawns[1])
	}
}

func TestHomeNeedsExactCountAndPaysTen(t *testing.T) {
	s := pos(t, 0, [4]int{68, nest, nest, nest}, [4]int{nest, nest, nest, nest}, 4, 3)
	if got := s.legal(); !slices.Equal(got, []string{"0/3"}) {
		t.Fatalf("only an exact 3 gets home, got %v", got)
	}
	if err := s.play("0/3"); err != nil || s.pawns[0][0] != home || !slices.Contains(s.pending, homeBonus) {
		t.Fatalf("%v %v %v", err, s.pawns[0], s.pending)
	}
}

func TestDoublesRollAgainAndThirdForfeits(t *testing.T) {
	s := pos(t, 0, [4]int{5, 9, nest, nest}, [4]int{nest, nest, nest, nest})
	s.dbl, s.dcount = true, 2
	// Force the next roll to be doubles by searching for a seed that gives them.
	for seed := uint64(0); ; seed++ {
		c := s.clone()
		c.rng = seed
		c.endTurn()
		if c.roll[0] == c.roll[1] {
			if c.turn != 0 || c.pawns[0][1] != nest || c.dbl || len(c.pending) != 0 {
				t.Fatalf("third double: turn %d pawns %v", c.turn, c.pawns[0])
			}
			return
		}
	}
}

func TestSeats(t *testing.T) {
	for n, want := range map[int]int{1: 2, 2: 3, 3: 4} {
		seats, err := New().Seats(engine.Blue, n)
		if err != nil || len(seats) != want || !slices.Contains(seats, engine.Blue) {
			t.Fatalf("%d opponents: %v %v", n, seats, err)
		}
	}
	if _, err := New().Seats(engine.White, 1); err == nil {
		t.Fatal("white is not a seat")
	}
}

// Play whole games with random legal moves and check the board stays sane.
func TestRandomGamesFinishAndKeepInvariants(t *testing.T) {
	e := New()
	for seed := uint64(1); seed <= 20; seed++ {
		r := rand.New(rand.NewPCG(seed, seed))
		seats, _ := e.Seats(engine.Red, 1+int(seed%3))
		s := &state{colors: seats, rng: seed}
		s.pawns = make([][4]int, len(seats))
		for i := range s.pawns {
			s.pawns[i] = [4]int{nest, nest, nest, nest}
		}
		s.rollDice()
		pos := s.String()
		for step := 0; ; step++ {
			if step > 20000 {
				t.Fatalf("seed %d: game did not finish", seed)
			}
			if st, _ := e.Status(pos); st != engine.StatusOngoing {
				break
			}
			moves, _ := e.LegalMoves(pos)
			var mv string
			if step%2 == 0 {
				mv = moves[r.IntN(len(moves))]
			} else { // the AI plays every other step, which also exercises BestMove
				res, err := e.BestMove(context.Background(), pos)
				if err != nil {
					t.Fatal(err)
				}
				mv = res.Move
			}
			next, err := e.Apply(pos, mv)
			if err != nil {
				t.Fatalf("seed %d: %s on %s: %v", seed, mv, pos, err)
			}
			pos = next
			c, _ := parse(pos)
			checkSquares(t, c)
		}
	}
}

func checkSquares(t *testing.T, s *state) {
	t.Helper()
	seen := map[int][]engine.Color{}
	for ci := range s.colors {
		for _, p := range s.pawns[ci] {
			if p >= 0 && p < home {
				k := squareKey(s, ci, p)
				seen[k] = append(seen[k], s.colors[ci])
			}
		}
	}
	for k, cs := range seen {
		if len(cs) > 2 || (len(cs) == 2 && cs[0] != cs[1]) {
			t.Fatalf("square %d holds %v in %s", k, cs, s)
		}
	}
}
