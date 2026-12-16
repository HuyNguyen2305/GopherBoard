package estates

import (
	"context"
	"fmt"
	"math/rand/v2"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// Engine implements engine.Engine, engine.MultiSeat, engine.Private and engine.Brisk for the game.
type Engine struct{}

var (
	_ engine.Engine    = Engine{}
	_ engine.MultiSeat = Engine{}
	_ engine.Private   = Engine{}
	_ engine.Brisk     = Engine{}
)

func New() Engine { return Engine{} }

func (Engine) Type() engine.GameType { return engine.Estates }

var seatOrder = []engine.Color{engine.Red, engine.Blue, engine.Yellow, engine.Green}

// Seats puts the human on their colour and the AIs on the next colours round the table.
func (Engine) Seats(human engine.Color, opponents int) ([]engine.Color, error) {
	h := -1
	for i, c := range seatOrder {
		if c == human {
			h = i
		}
	}
	if h < 0 {
		return nil, fmt.Errorf("%w: %q is not an estates colour", engine.ErrIllegalMove, human)
	}
	if opponents < 1 || opponents > 3 {
		return nil, fmt.Errorf("%w: estates needs 1 to 3 opponents", engine.ErrIllegalMove)
	}
	var seats []engine.Color
	for i := range opponents + 1 {
		seats = append(seats, seatOrder[(h+i)%4])
	}
	return seats, nil
}

// StartPositionFor gives everyone $1500 on Go; who plays first is random.
func (Engine) StartPositionFor(seats []engine.Color) string {
	return newState(seats, rand.IntN(len(seats)), rand.Uint64()).String()
}

func (e Engine) StartPosition() string {
	return e.StartPositionFor([]engine.Color{engine.Red, engine.Blue})
}

func (Engine) SideToMove(pos string) (engine.Color, error) {
	s, err := parse(pos)
	if err != nil {
		return "", err
	}
	return s.Seats[s.mover()], nil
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
	return engine.Status(string(s.Seats[w]) + "_won"), nil
}

func (Engine) BestMove(ctx context.Context, pos string) (engine.SearchResult, error) {
	s, err := parse(pos)
	if err != nil {
		return engine.SearchResult{}, err
	}
	moves := s.legal()
	if len(moves) == 0 {
		return engine.SearchResult{}, fmt.Errorf("%w: no legal move", engine.ErrIllegalMove)
	}
	if err := ctx.Err(); err != nil {
		return engine.SearchResult{}, err
	}
	return engine.SearchResult{Move: s.choose(moves), Depth: 1, Nodes: int64(len(moves))}, nil
}

// View hides the dice generator's state, so nobody can work out the next roll from the position.
func (Engine) View(pos string, _ engine.Color) string {
	s, err := parse(pos)
	if err != nil {
		return ""
	}
	s.Rng, s.Deck = 0, nil
	return s.String()
}

// Brisk: only the roll is worth a pause; buying, passing, building and ending a turn follow at once.
func (Engine) Brisk(move string) bool { return move != "roll" }
