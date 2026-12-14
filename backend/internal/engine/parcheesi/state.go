// Package parcheesi implements the rules of Parcheesi for 2 to 4 players.
//
// Rules follow the Northwestern "Software Construction" Parcheesi spec
// (users.cs.northwestern.edu/~robby/courses/395-2017-spring/parcheesi.html):
// two dice used one at a time, a 5 (or two dice summing to 5) to enter, bop
// bonus 20, home bonus 10, blockades, doubles roll again, three doubles send
// the furthest pawn back. The board layout (68 ring squares, 12 safety squares,
// a 7-square home row) is the standard one; the spec only gives it as pictures.
//
// Dice are part of the position: the position string carries the roll for the
// side to move and the state of a small random generator, so every method is a
// pure function of its input and a game can be saved and replayed.
package parcheesi

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// Pawn progress `p` counts steps from the colour's entry square:
//
//	-1        in the nest
//	0..63     on the 68-square ring (absolute square = entry + p, mod 68)
//	64..70    on the colour's own 7-square home row
//	71        home
const (
	nest     = -1
	lastRing = 63
	home     = 71
	ringSize = 68
	armSize  = 17
)

// seatOrder is the turn order; a colour's index is also the arm of the board it owns.
var seatOrder = []engine.Color{engine.Red, engine.Blue, engine.Yellow, engine.Green}

const letters = "rbyg"

type state struct {
	colors  []engine.Color // who plays, in turn order
	turn    int            // index into colors
	pawns   [][4]int       // progress of each colour's four pawns
	pending []int          // mini-moves still to play: die values and 10/20 bonuses
	roll    []int          // the dice rolled for this turn (for display)
	dbl     bool           // this roll was doubles, so the same side rolls again
	dcount  int            // doubles rolled in a row this turn, including this roll
	rng     uint64
}

func armOf(c engine.Color) int {
	for i, o := range seatOrder {
		if o == c {
			return i
		}
	}
	return -1
}

// entryAbs is the ring square a colour's pawns enter on.
func entryAbs(arm int) int { return (armSize*arm + 13) % ringSize }

func ringAbs(arm, p int) int { return (entryAbs(arm) + p) % ringSize }

// isSafe reports whether an absolute ring square is a safety square: each arm
// has three (the entry square and the squares 7 and 12 further on).
func isSafe(abs int) bool {
	for a := range seatOrder {
		for _, k := range []int{0, 7, 12} {
			if (entryAbs(a)+k)%ringSize == abs {
				return true
			}
		}
	}
	return false
}

// squareKey identifies the square a pawn at progress q of colour index ci is on:
// the ring square (shared by everyone) or a private home-row square.
func squareKey(s *state, ci, q int) int {
	if q <= lastRing {
		return ringAbs(armOf(s.colors[ci]), q)
	}
	return 100 + ci*10 + (q - 64)
}

// at lists who stands on a square: (colour index, pawn index) pairs.
func (s *state) at(key int) [][2]int {
	var out [][2]int
	for ci := range s.colors {
		for pi, p := range s.pawns[ci] {
			if p >= 0 && p < home && squareKey(s, ci, p) == key {
				out = append(out, [2]int{ci, pi})
			}
		}
	}
	return out
}

// blockade reports whether two pawns of one colour share the square.
func (s *state) blockade(key int) bool {
	occ := s.at(key)
	return len(occ) >= 2 && s.colors[occ[0][0]] == s.colors[occ[1][0]]
}

// ---- encoding ---------------------------------------------------------------
//
// "r|ry|-1,-1,-1,-1;0,5,-1,-1|3,4|3,4|0|1|12345"
//  turn | colours | pawns per colour | pending | roll | doubles? | doubles count | rng

func csv(v []int) string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

func parseCSV(f string) ([]int, error) {
	if f == "" {
		return nil, nil
	}
	var out []int
	for _, x := range strings.Split(f, ",") {
		n, err := strconv.Atoi(x)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func (s *state) String() string {
	var cs strings.Builder
	groups := make([]string, len(s.colors))
	for i, c := range s.colors {
		cs.WriteByte(letters[armOf(c)])
		groups[i] = csv(s.pawns[i][:])
	}
	dbl := "0"
	if s.dbl {
		dbl = "1"
	}
	return fmt.Sprintf("%c|%s|%s|%s|%s|%s|%d|%d", letters[armOf(s.colors[s.turn])], cs.String(),
		strings.Join(groups, ";"), csv(s.pending), csv(s.roll), dbl, s.dcount, s.rng)
}

var errBadPosition = errors.New("bad parcheesi position")

func parse(pos string) (*state, error) {
	f := strings.Split(pos, "|")
	if len(f) != 8 || len(f[0]) != 1 {
		return nil, errBadPosition
	}
	s := &state{}
	for _, l := range f[1] {
		i := strings.IndexRune(letters, l)
		if i < 0 {
			return nil, errBadPosition
		}
		s.colors = append(s.colors, seatOrder[i])
	}
	if len(s.colors) < 2 {
		return nil, errBadPosition
	}
	s.turn = strings.Index(f[1], f[0])
	groups := strings.Split(f[2], ";")
	if s.turn < 0 || len(groups) != len(s.colors) {
		return nil, errBadPosition
	}
	s.pawns = make([][4]int, len(groups))
	for i, g := range groups {
		v, err := parseCSV(g)
		if err != nil || len(v) != 4 {
			return nil, errBadPosition
		}
		for j, p := range v {
			if p < nest || p > home {
				return nil, errBadPosition
			}
			s.pawns[i][j] = p
		}
	}
	var err error
	if s.pending, err = parseCSV(f[3]); err != nil {
		return nil, errBadPosition
	}
	if s.roll, err = parseCSV(f[4]); err != nil {
		return nil, errBadPosition
	}
	s.dbl = f[5] == "1"
	if s.dcount, err = strconv.Atoi(f[6]); err != nil {
		return nil, errBadPosition
	}
	if s.rng, err = strconv.ParseUint(f[7], 10, 64); err != nil {
		return nil, errBadPosition
	}
	return s, nil
}

func (s *state) clone() *state {
	c := *s
	c.colors = append([]engine.Color(nil), s.colors...)
	c.pawns = append([][4]int(nil), s.pawns...)
	c.pending = append([]int(nil), s.pending...)
	c.roll = append([]int(nil), s.roll...)
	return &c
}

// ---- dice -------------------------------------------------------------------

// die draws 1..6 from a splitmix64 generator kept in the position.
func (s *state) die() int {
	s.rng += 0x9E3779B97F4A7C15
	z := s.rng
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	z ^= z >> 31
	return int(z%6) + 1
}

// rollDice rolls for the side to move and sets up its mini-moves.
func (s *state) rollDice() {
	d1, d2 := s.die(), s.die()
	s.roll = []int{d1, d2}
	s.dbl = d1 == d2
	if s.dbl {
		s.dcount++
	} else {
		s.dcount = 0
	}
	s.pending = []int{d1, d2}
	switch {
	case s.dbl && s.dcount >= 3:
		// Third double in a row: the roll is forfeit and the furthest pawn goes back.
		s.pending, s.dbl = nil, false
		best := -1
		for i, p := range s.pawns[s.turn] {
			if p > nest && p < home && (best < 0 || p > s.pawns[s.turn][best]) {
				best = i
			}
		}
		if best >= 0 {
			s.pawns[s.turn][best] = nest
		}
	case s.dbl && !s.hasPawnIn(nest):
		// Doubles with every pawn out: play the tops and the bottoms (7 - d).
		s.pending = []int{d1, d1, 7 - d1, 7 - d1}
	}
}

func (s *state) hasPawnIn(p int) bool {
	for _, q := range s.pawns[s.turn] {
		if q == p {
			return true
		}
	}
	return false
}

// endTurn passes play on: another roll for the same side after doubles,
// otherwise the next colour.
func (s *state) endTurn() {
	s.pending = nil
	if !s.dbl {
		s.turn = (s.turn + 1) % len(s.colors)
		s.dcount = 0
	}
	s.rollDice()
}

func (s *state) winner() int {
	for ci, ps := range s.pawns {
		if ps == [4]int{home, home, home, home} {
			return ci
		}
	}
	return -1
}
