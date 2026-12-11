package stockfish

import (
	"slices"

	"context"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/chessrules"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	r := parse([]string{
		"info depth 10 seldepth 14 score cp 35 nodes 12345 pv e2e4",
		"info depth 11 score mate 3 nodes 20000 pv d1h5",
		"bestmove d1h5 ponder g6h5",
	})
	if r.BestMove != "d1h5" || r.Score != MateScore-3 || r.Depth != 11 || r.Nodes != 20000 {
		t.Fatalf("unexpected parse: %+v", r)
	}
}

// TestPoolWithRealStockfish runs only when a stockfish binary is available.
func TestPoolWithRealStockfish(t *testing.T) {
	path := os.Getenv("STOCKFISH_PATH")
	if path == "" {
		path = "stockfish"
	}
	if _, err := exec.LookPath(path); err != nil {
		t.Skip("stockfish not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, path, 2, 1, 16)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	e := &Engine{Pool: pool, Depth: 8}
	// Scholar's mate in one for white: Qxf7#.
	fen := "r1bqkbnr/pppp1ppp/2n5/4p3/2B1P3/5Q2/PPPP1PPP/RNB1K1NR w KQkq - 4 4"
	res, err := e.BestMove(ctx, fen)
	if err != nil {
		t.Fatal(err)
	}
	if res.Move != "f3f7" {
		t.Fatalf("expected f3f7, got %+v", res)
	}
}

func TestBlunderChance(t *testing.T) {
	if blunderChance(1320) != 0 || blunderChance(2000) != 0 {
		t.Fatal("no slips at or above Stockfish's floor")
	}
	if got := blunderChance(800); got != blunderMax {
		t.Fatalf("800 Elo slips %v, want %v", got, blunderMax)
	}
	if blunderChance(100) != blunderMax || !(blunderChance(1000) > 0 && blunderChance(1000) < blunderMax) {
		t.Fatal("slip rate must clamp at the floor and rise below 1320")
	}
}

// At 800 Elo some replies are random slips (no search: depth 0) and some are
// Stockfish's own weakest-setting search; every one must be a legal move.
func TestLowEloMixesSlipsAndSearches(t *testing.T) {
	path := os.Getenv("STOCKFISH_PATH")
	if path == "" {
		path = "stockfish"
	}
	if _, err := exec.LookPath(path); err != nil {
		t.Skip("stockfish not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, path, 2, 1, 16)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	e := &Engine{Pool: pool, Depth: 4}
	legal, _ := chessrules.LegalMoves(chessrules.StartFEN)
	slips, searches := 0, 0
	for i := 0; i < 40; i++ { // either count stays 0 with chance about 1e-9
		res, err := e.BestMove(engine.WithElo(ctx, engine.LowestElo), chessrules.StartFEN)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(legal, res.Move) {
			t.Fatalf("illegal move %q", res.Move)
		}
		if res.Depth == 0 {
			slips++
		} else {
			searches++
		}
	}
	if slips == 0 || searches == 0 {
		t.Fatalf("expected both slips and searches, got %d and %d", slips, searches)
	}
}
