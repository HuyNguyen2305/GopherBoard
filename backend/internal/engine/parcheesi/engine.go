package parcheesi

import (
	"context"
	"fmt"
	"math/rand/v2"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// Engine implements engine.Engine and engine.MultiSeat for Parcheesi.
type Engine struct{}

var (
	_ engine.Engine    = Engine{}
	_ engine.MultiSeat = Engine{}
)

func New() Engine { return Engine{} }

func (Engine) Type() engine.GameType { return engine.Parcheesi }

// Seats puts the human on their colour and spreads the AIs round the board:
// one opponent sits opposite, two or three fill the next seats counter-clockwise.
func (Engine) Seats(human engine.Color, opponents int) ([]engine.Color, error) {
	h := armOf(human)
	if h < 0 {
		return nil, fmt.Errorf("%w: %q is not a parcheesi colour", engine.ErrIllegalMove, human)
	}
	if opponents < 1 || opponents > 3 {
		return nil, fmt.Errorf("%w: parcheesi needs 1 to 3 opponents", engine.ErrIllegalMove)
	}
	offsets := map[int][]int{1: {0, 2}, 2: {0, 1, 2}, 3: {0, 1, 2, 3}}[opponents]
	have := map[int]bool{}
	for _, o := range offsets {
		have[(h+o)%4] = true
	}
	var seats []engine.Color // turn order is the board order, not the human's order
	for i, c := range seatOrder {
		if have[i] {
			seats = append(seats, c)
		}
	}
	return seats, nil
}

// StartPositionFor deals the first roll to the first seat.
func (Engine) StartPositionFor(seats []engine.Color) string {
	s := &state{colors: seats, rng: rand.Uint64()}
	s.pawns = make([][4]int, len(seats))
	for i := range s.pawns {
		s.pawns[i] = [4]int{nest, nest, nest, nest}
	}
	s.rollDice()
	return s.String()
}

func (e Engine) StartPosition() string {
	return e.StartPositionFor([]engine.Color{engine.Red, engine.Yellow})
}

func (Engine) SideToMove(pos string) (engine.Color, error) {
	s, err := parse(pos)
	if err != nil {
		return "", err
	}
	return s.colors[s.turn], nil
}

func (Engine) LegalMoves(pos string) ([]string, error) {
	s, err := parse(pos)
	if err != nil {
		return nil, err
	}
	if s.winner() >= 0 {
		return nil, nil
	}
	return s.legal(), nil
}

func (Engine) Apply(pos, move string) (string, error) {
	s, err := parse(pos)
	if err != nil {
		return "", err
	}
	if err := s.apply(move); err != nil {
		return "", err
	}
	return s.String(), nil
}

func (Engine) Status(pos string) (engine.Status, error) {
	s, err := parse(pos)
	if err != nil {
		return "", err
	}
	if w := s.winner(); w >= 0 {
		return engine.Status(string(s.colors[w]) + "_won"), nil
	}
	return engine.StatusOngoing, nil
}

// BestMove is a one-move look-ahead: it plays each legal move on a copy of the
// position and keeps the one that leaves the mover best placed. Dice make deeper
// search expensive for little gain, so this is deliberately a heuristic.
func (Engine) BestMove(ctx context.Context, pos string) (engine.SearchResult, error) {
	s, err := parse(pos)
	if err != nil {
		return engine.SearchResult{}, err
	}
	moves := s.legal()
	best, bestScore := moves[0], -1<<31
	for _, m := range moves {
		if err := ctx.Err(); err != nil {
			return engine.SearchResult{}, err
		}
		if m == passMove {
			continue
		}
		c := s.clone()
		if c.play(m) != nil {
			continue
		}
		if sc := c.evaluate(s.turn); sc > bestScore {
			best, bestScore = m, sc
		}
	}
	return engine.SearchResult{Move: best, Score: bestScore, Depth: 1, Nodes: int64(len(moves))}, nil
}

// evaluate scores a position for colour index me: progress, bonuses still to
// play, safe squares and blockades are good; being within a die roll of an
// opponent behind you on an unsafe square is bad; opponents' progress counts against.
func (s *state) evaluate(me int) int {
	score := 0
	for _, b := range s.pending {
		if s.turn == me && b >= homeBonus {
			score += b * 3 // an unspent bonus is worth a lot, and bops give 20 of them
		}
	}
	for ci := range s.colors {
		for pi, p := range s.pawns[ci] {
			v := 0
			if p >= 0 {
				v = (p + 1) * 4
			}
			if p == home {
				v = 400
			}
			if ci != me {
				score -= v / 2
				continue
			}
			score += v
			if p < 0 || p > lastRing {
				continue
			}
			key := squareKey(s, ci, p)
			switch {
			case s.blockade(key):
				score += 15
			case isSafe(key):
				score += 20
			case s.exposed(ci, pi):
				score -= 10 + p // the further along, the more a bop costs
			}
		}
	}
	return score
}

// exposed reports whether an opponent pawn stands 1 to 12 squares behind pawn pi
// of colour ci (within reach of one or two dice).
func (s *state) exposed(ci, pi int) bool {
	abs := squareKey(s, ci, s.pawns[ci][pi])
	for oi := range s.colors {
		if oi == ci {
			continue
		}
		for _, q := range s.pawns[oi] {
			if q < 0 || q > lastRing {
				continue
			}
			gap := (abs - ringAbs(armOf(s.colors[oi]), q) + ringSize) % ringSize
			if gap >= 1 && gap <= 12 {
				return true
			}
		}
	}
	return false
}
