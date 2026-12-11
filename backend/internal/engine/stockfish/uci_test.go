package stockfish

import (
	"context"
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
