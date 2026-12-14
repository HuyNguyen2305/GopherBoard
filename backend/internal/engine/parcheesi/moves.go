package parcheesi

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

const (
	bopBonus  = 20
	homeBonus = 10
	passMove  = "pass"
)

// target works out whether pawn pi of colour ci can advance v squares. It
// returns the pawn it would bop, if any ([2]int{-1,-1} for none).
func (s *state) target(ci, pi, v int) (newP int, bop [2]int, ok bool) {
	none := [2]int{-1, -1}
	bop = none
	p := s.pawns[ci][pi]
	if p == home || v <= 0 {
		return 0, none, false
	}
	entering := p == nest
	from := p + 1 // first square stepped onto
	if entering {
		if v != 5 {
			return 0, none, false
		}
		newP, from = 0, 0
	} else {
		newP = p + v
		if newP > home {
			return 0, none, false // home needs an exact count
		}
	}
	// No pawn may pass or land on a blockade, not even one of its own colour.
	for q := from; q <= newP && q < home; q++ {
		if s.blockade(squareKey(s, ci, q)) {
			return 0, none, false
		}
	}
	if newP < home && newP <= lastRing {
		key := squareKey(s, ci, newP)
		for _, o := range s.at(key) {
			if o[0] == ci {
				continue // joining one of our own pawns makes a blockade
			}
			// Another colour alone on the square: bop it, unless it is safe.
			// The one exception is a pawn entering onto its own entry square.
			if isSafe(key) && !entering {
				return 0, none, false
			}
			bop = o
		}
	}
	return newP, bop, true
}

// moves lists every legal move for the side to move as strings:
// "pawn/value" (pawn index 0-3, die or bonus value) or "pawn/a+b" to enter
// with two dice that add up to 5. Pawns standing on the same square are
// interchangeable, so only the first of them is offered.
func (s *state) moves() []string {
	var out []string
	ci := s.turn
	values := slices.Clone(s.pending)
	slices.Sort(values)
	values = slices.Compact(values)
	seenP := map[int]bool{}
	for pi, p := range s.pawns[ci] {
		if seenP[p] {
			continue
		}
		seenP[p] = true
		for _, v := range values {
			if _, _, ok := s.target(ci, pi, v); ok {
				out = append(out, fmt.Sprintf("%d/%d", pi, v))
			}
		}
		if p == nest { // two dice that make a 5
			for i, a := range s.pending {
				for _, b := range s.pending[i+1:] {
					if a+b == 5 && a != 5 && b != 5 {
						if _, _, ok := s.target(ci, pi, 5); ok {
							m := fmt.Sprintf("%d/%d+%d", pi, min(a, b), max(a, b))
							if !slices.Contains(out, m) {
								out = append(out, m)
							}
						}
					}
				}
			}
		}
	}
	return out
}

// legal is moves(), or just "pass" when nothing can be played.
func (s *state) legal() []string {
	if m := s.moves(); len(m) > 0 {
		return m
	}
	return []string{passMove}
}

// play carries out one move on s (which must be a copy) without ending the turn.
func (s *state) play(move string) error {
	if !slices.Contains(s.moves(), move) {
		return fmt.Errorf("%w: %q", engine.ErrIllegalMove, move)
	}
	pawn, val, _ := strings.Cut(move, "/")
	pi, _ := strconv.Atoi(pawn)
	ci := s.turn
	used := []int{}
	for _, x := range strings.Split(val, "+") {
		n, _ := strconv.Atoi(x)
		used = append(used, n)
	}
	step := used[0]
	if len(used) == 2 {
		step = 5 // two dice that make a 5: only entering uses this
	}
	newP, bop, _ := s.target(ci, pi, step)
	for _, u := range used {
		i := slices.Index(s.pending, u)
		s.pending = slices.Delete(s.pending, i, i+1)
	}
	s.pawns[ci][pi] = newP
	if bop[0] >= 0 {
		s.pawns[bop[0]][bop[1]] = nest
		s.pending = append(s.pending, bopBonus)
	}
	if newP == home {
		s.pending = append(s.pending, homeBonus)
	}
	return nil
}

// settle ends the turn when nothing is left to play, or when what is left
// cannot be played.
func (s *state) settle() {
	if s.winner() >= 0 {
		s.pending = nil
		return
	}
	if len(s.pending) == 0 || len(s.moves()) == 0 {
		s.endTurn()
	}
}

func (s *state) apply(move string) error {
	if s.winner() >= 0 {
		return engine.ErrIllegalMove
	}
	if move == passMove {
		if len(s.moves()) > 0 {
			return fmt.Errorf("%w: you have a move to play", engine.ErrIllegalMove)
		}
		s.endTurn()
		return nil
	}
	if err := s.play(move); err != nil {
		return err
	}
	s.settle()
	return nil
}
