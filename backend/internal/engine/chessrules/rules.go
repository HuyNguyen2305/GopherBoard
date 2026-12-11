// Package chessrules wraps github.com/notnil/chess so the rest of the backend
// can treat chess positions as FEN strings and moves as UCI strings ("e2e4").
//
// Note: because only the FEN is passed around, threefold repetition is not
// detected. Replaying the stored moves array would fix that if you need it.
package chessrules

import (
	"fmt"

	"github.com/notnil/chess"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

const StartFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func load(fen string) (*chess.Game, error) {
	opt, err := chess.FEN(fen)
	if err != nil {
		return nil, fmt.Errorf("chess: bad FEN: %w", err)
	}
	return chess.NewGame(opt), nil
}

func SideToMove(fen string) (engine.Color, error) {
	g, err := load(fen)
	if err != nil {
		return "", err
	}
	if g.Position().Turn() == chess.White {
		return engine.White, nil
	}
	return engine.Black, nil
}

func LegalMoves(fen string) ([]string, error) {
	g, err := load(fen)
	if err != nil {
		return nil, err
	}
	pos := g.Position()
	moves := g.ValidMoves()
	out := make([]string, len(moves))
	for i, m := range moves {
		out[i] = chess.UCINotation{}.Encode(pos, m)
	}
	return out, nil
}

func Apply(fen, move string) (string, error) {
	g, err := load(fen)
	if err != nil {
		return "", err
	}
	m, err := chess.UCINotation{}.Decode(g.Position(), move)
	if err != nil {
		return "", fmt.Errorf("%w: %s", engine.ErrIllegalMove, move)
	}
	if err := g.Move(m); err != nil {
		return "", fmt.Errorf("%w: %s", engine.ErrIllegalMove, move)
	}
	return g.Position().String(), nil
}

func Status(fen string) (engine.Status, error) {
	g, err := load(fen)
	if err != nil {
		return "", err
	}
	switch g.Outcome() {
	case chess.WhiteWon:
		return engine.StatusWhiteWon, nil
	case chess.BlackWon:
		return engine.StatusBlackWon, nil
	case chess.Draw:
		return engine.StatusDraw, nil
	}
	// notnil/chess only flags the fifty-move rule as claimable; treat it as a draw.
	if g.Position().HalfMoveClock() >= 100 {
		return engine.StatusDraw, nil
	}
	return engine.StatusOngoing, nil
}
