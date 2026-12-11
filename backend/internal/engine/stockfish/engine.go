package stockfish

import (
	"context"
	"errors"
	"math/rand/v2"
	"sort"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/chessrules"
)

// Engine implements engine.Engine for chess. Rules come from chessrules; the
// AI comes from a pool of Stockfish processes. Pool may be nil, in which case
// humans can still play each other but BestMove returns ErrNoStockfish.
type Engine struct {
	Pool  *Pool
	Depth int // depth for each candidate search
}

var ErrNoStockfish = errors.New("stockfish is not available")

var _ engine.Engine = (*Engine)(nil)

func (e *Engine) Type() engine.GameType                       { return engine.Chess }
func (e *Engine) StartPosition() string                       { return chessrules.StartFEN }
func (e *Engine) SideToMove(fen string) (engine.Color, error) { return chessrules.SideToMove(fen) }
func (e *Engine) LegalMoves(fen string) ([]string, error)     { return chessrules.LegalMoves(fen) }
func (e *Engine) Apply(fen, move string) (string, error)      { return chessrules.Apply(fen, move) }
func (e *Engine) Status(fen string) (engine.Status, error)    { return chessrules.Status(fen) }

// BestMove scores every legal move in parallel. One goroutine per candidate
// asks the pool for a process and runs "go depth N searchmoves <move>". The
// pool's size caps how many searches really run at once; the rest wait their
// turn on the pool's channel. When ctx ends we use whatever has finished.
//
// This is a teaching design: a single multi-threaded Stockfish search is
// stronger per CPU second, but this shows fan-out/fan-in clearly and also lets
// the UI show a score for every move.
func (e *Engine) BestMove(ctx context.Context, fen string) (engine.SearchResult, error) {
	if e.Pool == nil {
		return engine.SearchResult{}, ErrNoStockfish
	}
	if elo := engine.EloFrom(ctx); elo > 0 {
		// A weaker AI is one search with Stockfish's own strength limit: it
		// picks a human-like slip among its best few moves, which scoring
		// every move separately and taking the top one could never do.
		if rand.Float64() < blunderChance(elo) {
			if moves, err := chessrules.LegalMoves(fen); err == nil && len(moves) > 0 {
				return engine.SearchResult{Move: moves[rand.IntN(len(moves))]}, nil
			}
		}
		r, err := e.Pool.Search(ctx, SearchParams{FEN: fen, Depth: e.Depth, Elo: max(elo, engine.MinElo)})
		if err != nil {
			return engine.SearchResult{}, err
		}
		return engine.SearchResult{Move: r.BestMove, Score: r.Score, Depth: r.Depth, Nodes: r.Nodes}, nil
	}
	scores, err := e.ScoreMoves(ctx, fen)
	if err != nil {
		return engine.SearchResult{}, err
	}
	best := scores[0]
	return engine.SearchResult{Move: best.Move, Score: best.Score, Depth: best.Depth, Nodes: best.Nodes}, nil
}

// blunderChance is how often a game below Stockfish's own floor (MinElo) plays
// a random legal move instead of its search: 0 at MinElo, blunderMax at
// LowestElo. shortcut: a straight line, not calibrated against real ratings;
// tune blunderMax if 800 plays too strongly or too wildly.
const blunderMax = 0.6

func blunderChance(elo int) float64 {
	if elo >= engine.MinElo {
		return 0
	}
	return blunderMax * float64(engine.MinElo-max(elo, engine.LowestElo)) / float64(engine.MinElo-engine.LowestElo)
}

// Advise scores every legal move of fen in parallel, reporting each through
// engine.ReportProgress. It is BestMove without choosing: the browser shows
// the scores, so the human sees what each of their moves is worth.
func (e *Engine) Advise(ctx context.Context, fen string) error {
	_, err := e.ScoreMoves(ctx, fen)
	return err
}

// ScoredMove is one candidate's evaluation.
type ScoredMove struct {
	Move  string `json:"move"`
	Score int    `json:"score"`
	Depth int    `json:"depth"`
	Nodes int64  `json:"nodes"`
}

// ScoreMoves returns every candidate that finished, best first.
func (e *Engine) ScoreMoves(ctx context.Context, fen string) ([]ScoredMove, error) {
	if e.Pool == nil {
		return nil, ErrNoStockfish
	}
	moves, err := chessrules.LegalMoves(fen)
	if err != nil {
		return nil, err
	}
	if len(moves) == 0 {
		return nil, errors.New("no legal moves")
	}

	results := make(chan ScoredMove, len(moves)) // buffered so no goroutine leaks
	for _, m := range moves {
		go func(m string) {
			r, err := e.Pool.Search(ctx, SearchParams{
				FEN: fen, SearchMoves: []string{m}, Depth: e.Depth,
			})
			if err != nil || r.BestMove == "" {
				results <- ScoredMove{} // signals "no result" for this move
				return
			}
			results <- ScoredMove{Move: m, Score: r.Score, Depth: r.Depth, Nodes: r.Nodes}
		}(m)
	}

	var done []ScoredMove
	for range moves {
		if r := <-results; r.Move != "" {
			done = append(done, r)
			engine.ReportProgress(ctx, engine.Candidate{Move: r.Move, Score: r.Score, Depth: r.Depth})
		}
	}
	if len(done) == 0 {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("stockfish returned no evaluations")
	}
	sort.Slice(done, func(i, j int) bool { return done[i].Score > done[j].Score })
	return done, nil
}
