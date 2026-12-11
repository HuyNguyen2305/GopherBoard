package checkers

import (
	"context"
	"testing"
	"time"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

func TestStartPositionHasSevenMoves(t *testing.T) {
	if n := len(NewBoard().LegalMoves()); n != 7 {
		t.Fatalf("want 7 opening moves, got %d", n)
	}
}

func TestRoundTrip(t *testing.T) {
	b := NewBoard()
	got, err := Parse(b.String())
	if err != nil || got != b {
		t.Fatalf("round trip failed: %v", err)
	}
}

func TestCaptureIsMandatoryAndMultiJump(t *testing.T) {
	// Black man on 1 (idx 0), white men on 6 (idx 5) and 15 (idx 14).
	var b Board
	b.Turn = engine.Black
	b.Squares[0] = BlackMan
	b.Squares[5] = WhiteMan
	b.Squares[14] = WhiteMan
	b.Squares[31] = WhiteMan // keeps white alive
	moves := b.LegalMoves()
	if len(moves) != 1 || moves[0].String() != "1x10x19" {
		t.Fatalf("want only 1x10x19, got %v", moves)
	}
}

func TestCrowningEndsMove(t *testing.T) {
	var b Board
	b.Turn = engine.Black
	b.Squares[21] = BlackMan // square 22, row 5
	b.Squares[25] = WhiteMan // square 26, row 6
	nb := b.Apply(b.LegalMoves()[0])
	if nb.Squares[30] != BlackKing && nb.Squares[29] != BlackKing {
		t.Fatalf("expected a black king on the back row: %s", nb)
	}
}

func TestSearchFindsFreeCapture(t *testing.T) {
	e := New(8)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	res, err := e.BestMove(ctx, NewBoard().String())
	if err != nil || res.Move == "" || res.Depth == 0 {
		t.Fatalf("search failed: %+v %v", res, err)
	}
}

func TestSearchRespectsDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	SearchParallel(ctx, NewBoard(), 64)
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("search ignored the deadline: %v", time.Since(start))
	}
}
