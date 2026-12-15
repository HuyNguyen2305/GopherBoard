package dominoes

import (
	"context"
	"fmt"
	"strings"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// Engine implements engine.Engine and engine.MultiSeat for draw dominoes.
type Engine struct{}

var (
	_ engine.Engine    = Engine{}
	_ engine.MultiSeat = Engine{}
	_ engine.Private   = Engine{}
	_ engine.Brisk     = Engine{}
)

func New() Engine { return Engine{} }

func (Engine) Type() engine.GameType { return engine.Dominoes }

var seatOrder = []engine.Color{engine.Red, engine.Blue, engine.Yellow, engine.Green}

// Seats puts the human on their colour and the AIs on the next colours round
// the table, listed in table order. One AI is two seats, three AIs are four.
func (Engine) Seats(human engine.Color, opponents int) ([]engine.Color, error) {
	h := -1
	for i, c := range seatOrder {
		if c == human {
			h = i
		}
	}
	if h < 0 {
		return nil, fmt.Errorf("%w: %q is not a dominoes colour", engine.ErrIllegalMove, human)
	}
	if opponents < 1 || opponents > 3 {
		return nil, fmt.Errorf("%w: dominoes needs 1 to 3 opponents", engine.ErrIllegalMove)
	}
	var seats []engine.Color
	for i := range opponents + 1 {
		seats = append(seats, seatOrder[(h+i)%4])
	}
	return seats, nil
}

// StartPositionFor deals the tiles; who moves first is random.
func (Engine) StartPositionFor(seats []engine.Color) string { return deal(seats).String() }

func (e Engine) StartPosition() string {
	return e.StartPositionFor([]engine.Color{engine.Red, engine.Blue})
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
	w, over := s.result()
	switch {
	case !over:
		return engine.StatusOngoing, nil
	case w < 0:
		return engine.StatusDraw, nil
	}
	return engine.Status(string(s.colors[w]) + "_won"), nil
}

// BestMove is a heuristic that looks only at the mover's own hand and the
// board, never at other hands: it prefers heavy tiles (fewer pips left if the
// game blocks) and moves that leave ends it can follow up on.
func (Engine) BestMove(ctx context.Context, pos string) (engine.SearchResult, error) {
	s, err := parse(pos)
	if err != nil {
		return engine.SearchResult{}, err
	}
	moves := s.legal()
	if len(moves) == 0 {
		return engine.SearchResult{}, fmt.Errorf("%w: no legal move", engine.ErrIllegalMove)
	}
	best, bestScore := moves[0], -1<<31
	for _, m := range moves {
		if err := ctx.Err(); err != nil {
			return engine.SearchResult{}, err
		}
		c := s.clone()
		if c.apply(m) != nil {
			continue
		}
		if sc := c.score(s.turn, m); sc > bestScore {
			best, bestScore = m, sc
		}
	}
	// Score stays 0: the service stores it on the move record that every browser
	// receives, and this score reflects how many tiles in the AI's hand still fit.
	return engine.SearchResult{Move: best, Depth: 1, Nodes: int64(len(moves))}, nil
}

// score rates a position for seat me after it played move m: the weight of
// the tile just played, plus one point for each tile still in hand that fits
// one of the open ends (so the next turn will not need a draw).
func (s *state) score(me int, m string) int {
	if m == drawMove || m == passMove {
		return 0
	}
	sc := int(m[0]-'0') + int(m[2]-'0')
	if m[0] == m[2] {
		sc += 3 // doubles only fit one way, so get rid of them early
	}
	if len(s.line) == 0 {
		return sc
	}
	l, r := s.line[0].a, s.line[len(s.line)-1].b
	for _, t := range s.hands[me] {
		if t.fits(l) || t.fits(r) {
			sc++
		}
	}
	return sc
}

// View hides what seat may not see: other hands and the boneyard become a
// tile count ("#5"). A seat that is not at the table sees every hand as a count.
func (Engine) View(pos string, seat engine.Color) string {
	f := strings.Split(pos, ";")
	if len(f) != 7 {
		return "" // never hand an unparsable (possibly unredacted) position to a browser
	}
	colors := strings.Split(f[1], ",")
	hands := strings.Split(f[4], "/")
	if len(hands) != len(colors) {
		return ""
	}
	for i, h := range hands {
		if engine.Color(colors[i]) != seat {
			hands[i] = count(h)
		}
	}
	f[4], f[5] = strings.Join(hands, "/"), count(f[5])
	return strings.Join(f, ";")
}

func count(tiles string) string {
	if tiles == "-" {
		return "#0"
	}
	return fmt.Sprintf("#%d", len(strings.Fields(tiles)))
}

// Brisk: drawing is not a considered reply, and an AI can draw a dozen tiles in a row.
func (Engine) Brisk(move string) bool { return move == drawMove }
