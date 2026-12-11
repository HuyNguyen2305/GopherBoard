package checkers

import (
	"context"
	"math"
	"sync/atomic"
)

const (
	manValue  = 100
	kingValue = 160
	winScore  = 100000
	infinity  = math.MaxInt32
)

// Evaluate scores the board from the point of view of the side to move.
func Evaluate(b Board) int {
	score := 0
	for sq, p := range b.Squares {
		if p == Empty {
			continue
		}
		r, _ := rowCol(sq)
		v := 0
		switch p {
		case BlackMan:
			v = manValue + r*2 // reward advancing toward the crowning row
		case WhiteMan:
			v = manValue + (7-r)*2
		default:
			v = kingValue
		}
		if p.Color() == b.Turn {
			score += v
		} else {
			score -= v
		}
	}
	return score
}

// rootResult is what each root goroutine sends back.
type rootResult struct {
	index int
	score int
	ok    bool // false if the search was cut off by the deadline
}

// searcher holds per-search counters shared by all goroutines (atomics only).
type searcher struct {
	nodes atomic.Int64
}

// SearchParallel runs iterative deepening. At each depth it starts one
// goroutine per root move. Each goroutine gets its own copy of the board,
// runs a plain sequential alpha-beta, and sends its score on a buffered
// channel. When ctx is done the current depth is thrown away and the best move
// from the last finished depth is returned.
func SearchParallel(ctx context.Context, b Board, maxDepth int) (Move, int, int, int64) {
	moves := b.LegalMoves()
	if len(moves) == 0 {
		return Move{}, -winScore, 0, 0
	}
	best, bestScore, doneDepth := moves[0], -infinity, 0
	s := &searcher{}

	for depth := 1; depth <= maxDepth; depth++ {
		results := make(chan rootResult, len(moves)) // buffered: workers never block
		for i, m := range moves {
			child := b.Apply(m) // a copy: Board is a value type
			go func(i int, child Board) {
				score, ok := s.alphaBeta(ctx, child, depth-1, -infinity, infinity)
				results <- rootResult{index: i, score: -score, ok: ok}
			}(i, child)
		}

		depthBest, depthScore, complete := 0, -infinity, true
		for range moves {
			r := <-results
			if !r.ok {
				complete = false
				continue
			}
			if r.score > depthScore {
				depthBest, depthScore = r.index, r.score
			}
		}
		if !complete {
			break // deadline hit mid-depth; keep the previous depth's answer
		}
		best, bestScore, doneDepth = moves[depthBest], depthScore, depth
		if len(moves) == 1 || depthScore >= winScore-100 {
			break
		}
	}
	return best, bestScore, doneDepth, s.nodes.Load()
}

// alphaBeta is a negamax search. It returns ok=false as soon as ctx is done.
func (s *searcher) alphaBeta(ctx context.Context, b Board, depth, alpha, beta int) (int, bool) {
	if s.nodes.Add(1)&1023 == 0 {
		select {
		case <-ctx.Done():
			return 0, false
		default:
		}
	}
	moves := b.LegalMoves()
	if len(moves) == 0 {
		return -winScore - depth, true // losing sooner is worse
	}
	if depth <= 0 {
		return Evaluate(b), true
	}
	for _, m := range moves {
		score, ok := s.alphaBeta(ctx, b.Apply(m), depth-1, -beta, -alpha)
		if !ok {
			return 0, false
		}
		score = -score
		if score >= beta {
			return beta, true
		}
		if score > alpha {
			alpha = score
		}
	}
	return alpha, true
}
