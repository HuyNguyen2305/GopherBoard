// Package engine defines the game-agnostic contract that every game
// (chess, checkers, ...) implements. The rest of the backend only talks to
// this interface, so adding a new game means adding one new implementation.
package engine

import (
	"context"
	"errors"
)

// GameType identifies which rules a game uses.
type GameType string

const (
	Chess     GameType = "chess"
	Checkers  GameType = "checkers"
	Parcheesi GameType = "parcheesi"
	Dominoes  GameType = "dominoes"
	Connect4  GameType = "connect4"
	Estates   GameType = "estates"
)

// Color is the side to move. Chess uses white/black; checkers maps its two
// sides onto the same values so the API stays uniform.
type Color string

const (
	White Color = "white"
	Black Color = "black"

	// Parcheesi seats, in turn order (counter-clockwise round the board).
	Red    Color = "red"
	Blue   Color = "blue"
	Yellow Color = "yellow"
	Green  Color = "green"
)

// Opposite returns the other side.
func (c Color) Opposite() Color {
	if c == White {
		return Black
	}
	return White
}

// Status describes whether a position is still being played.
type Status string

const (
	StatusOngoing  Status = "ongoing"
	StatusWhiteWon Status = "white_won"
	StatusBlackWon Status = "black_won"
	StatusDraw     Status = "draw"
)

// SearchResult is what an AI returns: the chosen move plus some numbers that
// are handy for logging and for the UI.
type SearchResult struct {
	Move  string `json:"move"`
	Score int    `json:"score"` // centipawns (chess) or material units (checkers), from the mover's view
	Depth int    `json:"depth"`
	Nodes int64  `json:"nodes"`
}

// Candidate is one reply an engine has scored while it is still thinking.
type Candidate struct {
	Move  string `json:"move"`
	Score int    `json:"score"` // centipawns from the mover's view
	Depth int    `json:"depth"`
}

type progressKey struct{}

// WithProgress returns a context whose searches call fn for every candidate
// they finish. fn is called from one goroutine at a time, so it needs no lock.
func WithProgress(ctx context.Context, fn func(Candidate)) context.Context {
	return context.WithValue(ctx, progressKey{}, fn)
}

// ReportProgress hands c to the callback set by WithProgress, if any.
func ReportProgress(ctx context.Context, c Candidate) {
	if fn, ok := ctx.Value(progressKey{}).(func(Candidate)); ok {
		fn(c)
	}
}

// Stockfish's own strength scale (UCI_Elo); it cannot go below MinElo. An Elo
// of 0 means full strength. LowestElo is the weakest the app offers: below
// MinElo the AI is Stockfish's weakest setting plus random slips.
const (
	LowestElo = 800
	MinElo    = 1320
	MaxElo    = 3190
)

type eloKey struct{}

// WithElo returns a context asking the engine to play at about this Elo.
// Engines with no strength setting (checkers) ignore it.
func WithElo(ctx context.Context, elo int) context.Context {
	return context.WithValue(ctx, eloKey{}, elo)
}

// EloFrom returns the Elo set by WithElo, or 0 for full strength.
func EloFrom(ctx context.Context) int {
	elo, _ := ctx.Value(eloKey{}).(int)
	return elo
}

// Advisor is implemented by engines that can score every legal move of a
// position, reporting each one through ReportProgress as it finishes. The
// service uses it to show the human their options while it is their turn.
type Advisor interface {
	Advise(ctx context.Context, pos string) error
}

// MultiSeat is implemented by games with more than two seats (Parcheesi).
// Seats picks the colours of a game with the human plus `opponents` AIs, in
// turn order; StartPositionFor then builds the first position for them.
type MultiSeat interface {
	Seats(human Color, opponents int) ([]Color, error)
	StartPositionFor(seats []Color) string
}

// Private is implemented by games with hidden information (dominoes hands).
// View returns pos as the given seat may see it, with everything secret taken
// out. An empty seat is a spectator and sees no secrets at all. The result is
// for browsers only: the engine itself never parses it.
type Private interface {
	View(pos string, seat Color) string
}

// Brisk is implemented by engines whose AI makes moves that need no thinking pause: the service
// answers those at once instead of waiting out the AI delay (a drawn tile, buying a property).
type Brisk interface {
	Brisk(move string) bool
}

// ErrIllegalMove is returned by Apply when the move is not legal.
var ErrIllegalMove = errors.New("illegal move")

// Engine is implemented by StockfishEngine and CheckersEngine.
//
// Positions are opaque strings (FEN for chess, a compact board string for
// checkers) so they can be stored in MongoDB and sent to the browser as-is.
// Every method must be safe to call from many goroutines at once: positions
// are values, never shared mutable state.
type Engine interface {
	Type() GameType
	StartPosition() string
	SideToMove(pos string) (Color, error)
	LegalMoves(pos string) ([]string, error)
	Apply(pos, move string) (string, error)
	Status(pos string) (Status, error)
	// BestMove searches until it finds a move or ctx is done. Implementations
	// should return the best move found so far when the deadline hits.
	BestMove(ctx context.Context, pos string) (SearchResult, error)
}
