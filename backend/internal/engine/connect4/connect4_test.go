package connect4

import (
	"context"
	"errors"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// play drops discs for the columns named in moves ("4453..."), alternating sides, white first.
func play(t *testing.T, moves string) Board {
	t.Helper()
	b := NewBoard()
	for _, ch := range moves {
		col := int(ch - '1')
		if col < 0 || col >= Cols || !b.open(col) || b.Status() != engine.StatusOngoing {
			t.Fatalf("cannot play %q in %q", string(ch), moves)
		}
		b = b.Play(col)
	}
	return b
}

// naiveWinner looks at a position string cell by cell, with no bit tricks, so
// it can check the bitboard code against something independent. It returns
// 'w' or 'b' for the side that has four in a row, or 0.
func naiveWinner(pos string) byte {
	grid := pos[2:]
	at := func(r, c int) byte { // r = 0 is the bottom row
		if r < 0 || r >= Rows || c < 0 || c >= Cols {
			return 0
		}
		return grid[(Rows-1-r)*Cols+c]
	}
	for r := 0; r < Rows; r++ {
		for c := 0; c < Cols; c++ {
			p := at(r, c)
			if p == '.' {
				continue
			}
			for _, d := range [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}} {
				n := 1
				for n < 4 && at(r+n*d[0], c+n*d[1]) == p {
					n++
				}
				if n == 4 {
					return p
				}
			}
		}
	}
	return 0
}

func TestDiscsFallAndTurnsAlternate(t *testing.T) {
	b := play(t, "44")
	grid := b.String()[2:]
	if grid[35:] != "...w..." || grid[28:35] != "...b..." {
		t.Fatalf("white then black in column 4 should stack:\n%s", b)
	}
	if b.Turn != engine.White {
		t.Fatalf("turn = %s", b.Turn)
	}
}

func TestFourInARow(t *testing.T) {
	cases := []struct {
		name  string
		moves string
		want  engine.Status
	}{
		{"vertical", "1212121", engine.StatusWhiteWon},
		{"horizontal", "1525354", engine.StatusWhiteWon},
		{"diagonal rising to the right", "12234334744", engine.StatusWhiteWon},
		{"diagonal rising to the left", "76654554144", engine.StatusWhiteWon},
		{"black can win too", "12121232", engine.StatusBlackWon},
		{"three is not four", "121212", engine.StatusOngoing},
	}
	for _, c := range cases {
		if got := play(t, c.moves).Status(); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestCannotPlayInAFullColumnOrAfterTheEnd(t *testing.T) {
	e := New(4)
	full := play(t, "111111").String()
	if _, err := e.Apply(full, "1"); !errors.Is(err, engine.ErrIllegalMove) {
		t.Errorf("a seventh disc in a full column: %v", err)
	}
	won := play(t, "1212121").String()
	if _, err := e.Apply(won, "3"); !errors.Is(err, engine.ErrIllegalMove) {
		t.Errorf("a move after four in a row: %v", err)
	}
	if m, _ := e.LegalMoves(won); len(m) != 0 {
		t.Errorf("legal moves after the game is won: %v", m)
	}
	for _, bad := range []string{"0", "8", "x", "", "-1"} {
		if _, err := e.Apply(e.StartPosition(), bad); !errors.Is(err, engine.ErrIllegalMove) {
			t.Errorf("move %q: %v", bad, err)
		}
	}
	if m, _ := e.LegalMoves(full); len(m) != 6 || strings.Contains(strings.Join(m, ""), "1") {
		t.Errorf("legal moves with column 1 full: %v", m)
	}
}

func TestParseRoundTripAndRejectsImpossibleBoards(t *testing.T) {
	b := play(t, "4435")
	got, err := Parse(b.String())
	if err != nil || got != b {
		t.Fatalf("round trip: %v %v", got, err)
	}
	empty := strings.Repeat(".", 42)
	bad := []string{
		"", "w:", "x:" + empty, "w:" + empty + ".",
		"w:" + empty[:3] + "w" + empty[4:], // a disc in the top row with nothing under it
		"b:" + empty,                       // black cannot be first
		"w:" + empty[:35] + "w......",      // one white disc and white to move
	}
	for _, p := range bad {
		if _, err := Parse(p); err == nil {
			t.Errorf("Parse(%q) succeeded", p)
		}
	}
}

// A full board (21 discs each) with no four in a row is a draw. The board was found
// by random search; the naive scan confirms it has no line.
func TestDraw(t *testing.T) {
	pos := "w:wwbbwbwwbwbwwwwwbwbbbbbbwbwbwbbwwwbbwwbbbw"
	if naiveWinner(pos) != 0 {
		t.Fatal("test board has a line of four")
	}
	if st, err := New(4).Status(pos); err != nil || st != engine.StatusDraw {
		t.Fatalf("status = %q, %v", st, err)
	}
}

// The bitboard win test must agree with the cell-by-cell one on random games.
func TestRandomGamesAgreeWithNaiveScan(t *testing.T) {
	for g := 0; g < 3000; g++ {
		b := NewBoard()
		for b.Status() == engine.StatusOngoing {
			ms := b.LegalMoves()
			b = b.Play(ms[rand.IntN(len(ms))])
			want := naiveWinner(b.String())
			got := map[engine.Status]byte{engine.StatusWhiteWon: 'w', engine.StatusBlackWon: 'b'}[b.Status()]
			if want != got {
				t.Fatalf("naive scan says %q, bitboards say %q:\n%s", want, got, b)
			}
		}
	}
}

func best(t *testing.T, moves string, depth int) string {
	t.Helper()
	res, err := New(depth).BestMove(context.Background(), play(t, moves).String())
	if err != nil {
		t.Fatal(err)
	}
	return res.Move
}

func TestAITakesAWinAndBlocksALoss(t *testing.T) {
	// White has 1, 2, 3 on the floor and is to move: column 4 wins.
	if got := best(t, "152536", 4); got != "4" {
		t.Errorf("did not take the win: played %s", got)
	}
	// Black has 1, 2, 3 on the floor and white is to move: column 4 must be blocked.
	if got := best(t, "515263", 4); got != "4" {
		t.Errorf("did not block: played %s", got)
	}
}

func TestSearchRespectsDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	col, _, depth, _ := SearchParallel(ctx, NewBoard(), 64)
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("search ignored the deadline: %v", time.Since(start))
	}
	if col < 0 || col >= Cols || depth < 1 {
		t.Fatalf("no answer from a timed search: column %d, depth %d", col, depth)
	}
}

func TestAIBeatsRandomPlay(t *testing.T) {
	e := New(5)
	wins := 0
	rng := rand.New(rand.NewPCG(1, 2)) // seeded: the same games every run, so the test cannot fail by luck
	for g := 0; g < 12; g++ {
		ai := engine.White
		if g%2 == 1 {
			ai = engine.Black
		}
		pos := e.StartPosition()
		for {
			if st, _ := e.Status(pos); st != engine.StatusOngoing {
				if st == engine.StatusWhiteWon && ai == engine.White || st == engine.StatusBlackWon && ai == engine.Black {
					wins++
				}
				break
			}
			side, _ := e.SideToMove(pos)
			var move string
			if side == ai {
				res, err := e.BestMove(context.Background(), pos)
				if err != nil {
					t.Fatal(err)
				}
				move = res.Move
			} else {
				ms, _ := e.LegalMoves(pos)
				move = ms[rng.IntN(len(ms))]
			}
			var err error
			if pos, err = e.Apply(pos, move); err != nil {
				t.Fatalf("move %s: %v", move, err)
			}
		}
	}
	if wins < 11 {
		t.Fatalf("the AI won only %d of 12 games against random play", wins)
	}
}
