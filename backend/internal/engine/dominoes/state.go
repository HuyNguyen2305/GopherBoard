// Package dominoes implements draw dominoes (double-six, 2 to 4 players).
//
// Position string, fields separated by ";":
//
//	dom1;<colours>;<turn>;<line>;<hands>;<boneyard>;<passes>
//
// colours is comma-separated in turn order; turn indexes it. A tile is two
// digits ("63"). line lists the played tiles left to right as placed (the
// outer ends are the first tile's left pip and the last tile's right pip);
// hands are joined by "/"; boneyard is drawn from the front. "-" means empty.
// passes counts consecutive passes: when every seat has passed, play is blocked.
//
// Moves: "3-4@L" / "3-4@R" (tile as lo-hi, and the end it goes on), "draw", "pass".
package dominoes

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

const (
	drawMove = "draw"
	passMove = "pass"
)

type tile struct{ a, b int }

func (t tile) pips() int      { return t.a + t.b }
func (t tile) String() string { return fmt.Sprintf("%d%d", t.a, t.b) }
func (t tile) name() string   { return fmt.Sprintf("%d-%d", t.a, t.b) } // hands keep a <= b

type state struct {
	colors []engine.Color
	turn   int
	line   []tile
	hands  [][]tile
	yard   []tile
	passes int
}

// deal shuffles the 28 tiles and gives each seat its hand: 7 tiles for two
// players, 5 for three or four. The first seat to move is picked at random.
func deal(colors []engine.Color) *state {
	var all []tile
	for a := 0; a <= 6; a++ {
		for b := a; b <= 6; b++ {
			all = append(all, tile{a, b})
		}
	}
	rand.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	size := 7
	if len(colors) > 2 {
		size = 5
	}
	s := &state{colors: colors, turn: rand.IntN(len(colors)), hands: make([][]tile, len(colors))}
	for i := range s.hands {
		s.hands[i] = sortTiles(slices.Clone(all[i*size : (i+1)*size]))
	}
	s.yard = slices.Clone(all[len(colors)*size:])
	return s
}

func sortTiles(ts []tile) []tile {
	slices.SortFunc(ts, func(x, y tile) int {
		if x.a != y.a {
			return x.a - y.a
		}
		return x.b - y.b
	})
	return ts
}

func (s *state) clone() *state {
	c := *s
	c.line = slices.Clone(s.line)
	c.yard = slices.Clone(s.yard)
	c.hands = make([][]tile, len(s.hands))
	for i, h := range s.hands {
		c.hands[i] = slices.Clone(h)
	}
	return &c
}

func tilesString(ts []tile) string {
	if len(ts) == 0 {
		return "-"
	}
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = t.String()
	}
	return strings.Join(parts, " ")
}

func (s *state) String() string {
	cs := make([]string, len(s.colors))
	hs := make([]string, len(s.hands))
	for i, c := range s.colors {
		cs[i] = string(c)
		hs[i] = tilesString(s.hands[i])
	}
	return strings.Join([]string{"dom1", strings.Join(cs, ","), strconv.Itoa(s.turn),
		tilesString(s.line), strings.Join(hs, "/"), tilesString(s.yard), strconv.Itoa(s.passes)}, ";")
}

func parseTiles(f string) ([]tile, error) {
	if f == "-" {
		return nil, nil
	}
	var ts []tile
	for _, w := range strings.Fields(f) {
		if len(w) != 2 || w[0] < '0' || w[0] > '6' || w[1] < '0' || w[1] > '6' {
			return nil, fmt.Errorf("bad tile %q", w)
		}
		ts = append(ts, tile{int(w[0] - '0'), int(w[1] - '0')})
	}
	return ts, nil
}

func parse(pos string) (*state, error) {
	f := strings.Split(pos, ";")
	if len(f) != 7 || f[0] != "dom1" {
		return nil, fmt.Errorf("bad dominoes position %q", pos)
	}
	s := &state{}
	for _, c := range strings.Split(f[1], ",") {
		s.colors = append(s.colors, engine.Color(c))
	}
	var err error
	if s.turn, err = strconv.Atoi(f[2]); err != nil || s.turn < 0 || s.turn >= len(s.colors) {
		return nil, fmt.Errorf("bad turn in %q", pos)
	}
	if s.passes, err = strconv.Atoi(f[6]); err != nil {
		return nil, fmt.Errorf("bad passes in %q", pos)
	}
	if s.line, err = parseTiles(f[3]); err != nil {
		return nil, err
	}
	if s.yard, err = parseTiles(f[5]); err != nil {
		return nil, err
	}
	hands := strings.Split(f[4], "/")
	if len(hands) != len(s.colors) {
		return nil, fmt.Errorf("%d hands for %d seats", len(hands), len(s.colors))
	}
	for _, h := range hands {
		ts, err := parseTiles(h)
		if err != nil {
			return nil, err
		}
		s.hands = append(s.hands, ts)
	}
	return s, nil
}

// result says whether play has ended and who won. winner is -1 for a draw
// (a blocked game with equal pip counts).
func (s *state) result() (winner int, over bool) {
	for i, h := range s.hands {
		if len(h) == 0 {
			return i, true
		}
	}
	if s.passes < len(s.colors) {
		return -1, false
	}
	best, low := -1, 1<<30 // blocked: fewest pips left wins
	for i, h := range s.hands {
		p := 0
		for _, t := range h {
			p += t.pips()
		}
		switch {
		case p < low:
			best, low = i, p
		case p == low:
			best = -1
		}
	}
	return best, true
}

func (t tile) fits(end int) bool { return t.a == end || t.b == end }

func (s *state) legal() []string {
	if _, over := s.result(); over {
		return nil
	}
	hand := s.hands[s.turn]
	var moves []string
	if len(s.line) == 0 {
		for _, t := range hand {
			moves = append(moves, t.name()+"@L")
		}
		return moves
	}
	l, r := s.line[0].a, s.line[len(s.line)-1].b
	for _, t := range hand {
		if t.fits(l) {
			moves = append(moves, t.name()+"@L")
		}
		if t.fits(r) {
			moves = append(moves, t.name()+"@R")
		}
	}
	switch {
	case len(moves) > 0:
	case len(s.yard) > 0:
		moves = append(moves, drawMove)
	default:
		moves = append(moves, passMove)
	}
	return moves
}

func (s *state) apply(move string) error {
	if !slices.Contains(s.legal(), move) {
		return fmt.Errorf("%w: %q", engine.ErrIllegalMove, move)
	}
	switch move {
	case drawMove:
		s.hands[s.turn] = sortTiles(append(s.hands[s.turn], s.yard[0]))
		s.yard = s.yard[1:]
		return nil // the same seat plays on
	case passMove:
		s.passes++
		s.turn = (s.turn + 1) % len(s.colors)
		return nil
	}
	name, side, _ := strings.Cut(move, "@")
	t := tile{int(name[0] - '0'), int(name[2] - '0')}
	i := slices.Index(s.hands[s.turn], t)
	s.hands[s.turn] = slices.Delete(s.hands[s.turn], i, i+1)
	switch {
	case len(s.line) == 0:
		s.line = []tile{t}
	case side == "L":
		if t.b != s.line[0].a { // the inner pip must meet the end
			t = tile{t.b, t.a}
		}
		s.line = slices.Insert(s.line, 0, t)
	default:
		if t.a != s.line[len(s.line)-1].b {
			t = tile{t.b, t.a}
		}
		s.line = append(s.line, t)
	}
	s.passes = 0
	if len(s.hands[s.turn]) > 0 {
		s.turn = (s.turn + 1) % len(s.colors)
	}
	return nil
}
