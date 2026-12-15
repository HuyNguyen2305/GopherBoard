package connect4

import (
	"context"
	"math"
	"math/bits"
	"sync/atomic"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

const (
	winScore = 100000
	infinity = math.MaxInt32
)

// order tries the middle columns first: they are in more lines, and good moves
// first make alpha-beta cut much more.
var order = [Cols]int{3, 2, 4, 1, 5, 0, 6}

// windows holds a mask for each of the 69 places four discs can line up.
var windows = func() []uint64 {
	var ws []uint64
	line := func(c, r, dc, dr int) {
		var m uint64
		for i := 0; i < 4; i++ {
			m |= bit(c+i*dc, r+i*dr)
		}
		ws = append(ws, m)
	}
	for c := 0; c < Cols; c++ {
		for r := 0; r < Rows; r++ {
			if c+3 < Cols {
				line(c, r, 1, 0)
			}
			if r+3 < Rows {
				line(c, r, 0, 1)
			}
			if c+3 < Cols && r+3 < Rows {
				line(c, r, 1, 1)
			}
			if c+3 < Cols && r-3 >= 0 {
				line(c, r, 1, -1)
			}
		}
	}
	return ws
}()

var weight = [4]int{0, 1, 5, 25} // by how many of the four a side already holds

const centre = uint64(0b1111111) << (3 * 7)

// Evaluate scores the board from the point of view of the side to move: each
// line of four that only one side can still complete counts for it, the more
// discs in it the more, and the middle column is worth a little.
func Evaluate(b Board) int {
	me, them := b.stones[idx(b.Turn)], b.stones[1-idx(b.Turn)]
	score := 3 * (bits.OnesCount64(me&centre) - bits.OnesCount64(them&centre))
	for _, w := range windows {
		mine, theirs := bits.OnesCount64(me&w), bits.OnesCount64(them&w)
		switch {
		case theirs == 0:
			score += weight[mine]
		case mine == 0:
			score -= weight[theirs]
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
type searcher struct{ nodes atomic.Int64 }

// SearchParallel runs iterative deepening. At each depth it starts one
// goroutine per open column; each runs a plain sequential alpha-beta on its own
// copy of the board and sends its score on a buffered channel. When ctx is done
// the current depth is thrown away and the best column of the last finished
// depth is returned (0-based), with its score, depth and node count.
func SearchParallel(ctx context.Context, b Board, maxDepth int) (col, score, depth int, nodes int64) {
	var moves []int
	for _, c := range order {
		if b.Status() == engine.StatusOngoing && b.open(c) {
			moves = append(moves, c)
		}
	}
	if len(moves) == 0 {
		return -1, -winScore, 0, 0
	}
	best, bestScore, doneDepth := moves[0], -infinity, 0 // the middle-most column is the fallback
	s := &searcher{}

	for d := 1; d <= maxDepth; d++ {
		results := make(chan rootResult, len(moves)) // buffered: workers never block
		for i, c := range moves {
			child := b.Play(c) // a copy: Board is a value type
			go func(i int, child Board) {
				sc, ok := s.alphaBeta(ctx, child, d-1, -infinity, infinity)
				results <- rootResult{index: i, score: -sc, ok: ok}
			}(i, child)
		}
		depthBest, depthScore, complete := 0, -infinity, true
		for range moves {
			r := <-results
			if !r.ok {
				complete = false
				continue
			}
			// Equal scores keep the more central column (lower index in moves).
			if r.score > depthScore || (r.score == depthScore && r.index < depthBest) {
				depthBest, depthScore = r.index, r.score
			}
		}
		if !complete {
			break // deadline hit mid-depth; keep the previous depth's answer
		}
		best, bestScore, doneDepth = moves[depthBest], depthScore, d
		if len(moves) == 1 || depthScore >= winScore-100 || depthScore <= -winScore+100 {
			break // a forced result: looking deeper changes nothing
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
	if wins(b.stones[1-idx(b.Turn)]) {
		return -winScore - depth, true // the side that just moved made four: a faster win scores higher
	}
	if b.full() {
		return 0, true
	}
	if depth <= 0 {
		return Evaluate(b), true
	}
	for _, c := range order {
		if !b.open(c) {
			continue
		}
		score, ok := s.alphaBeta(ctx, b.Play(c), depth-1, -beta, -alpha)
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
