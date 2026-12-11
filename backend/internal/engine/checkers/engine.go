package checkers

import (
	"context"
	"fmt"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// Engine adapts the checkers rules and search to engine.Engine.
type Engine struct {
	MaxDepth int
}

func New(maxDepth int) *Engine { return &Engine{MaxDepth: maxDepth} }

var _ engine.Engine = (*Engine)(nil)

func (e *Engine) Type() engine.GameType { return engine.Checkers }
func (e *Engine) StartPosition() string { return NewBoard().String() }

func (e *Engine) SideToMove(pos string) (engine.Color, error) {
	b, err := Parse(pos)
	return b.Turn, err
}

func (e *Engine) LegalMoves(pos string) ([]string, error) {
	b, err := Parse(pos)
	if err != nil {
		return nil, err
	}
	moves := b.LegalMoves()
	out := make([]string, len(moves))
	for i, m := range moves {
		out[i] = m.String()
	}
	return out, nil
}

func (e *Engine) Apply(pos, move string) (string, error) {
	b, err := Parse(pos)
	if err != nil {
		return "", err
	}
	for _, m := range b.LegalMoves() {
		if m.String() == move {
			return b.Apply(m).String(), nil
		}
	}
	return "", fmt.Errorf("%w: %s", engine.ErrIllegalMove, move)
}

func (e *Engine) Status(pos string) (engine.Status, error) {
	b, err := Parse(pos)
	if err != nil {
		return "", err
	}
	return b.Status(), nil
}

func (e *Engine) BestMove(ctx context.Context, pos string) (engine.SearchResult, error) {
	b, err := Parse(pos)
	if err != nil {
		return engine.SearchResult{}, err
	}
	m, score, depth, nodes := SearchParallel(ctx, b, e.MaxDepth)
	if len(m.Path) == 0 {
		return engine.SearchResult{}, fmt.Errorf("checkers: no legal moves")
	}
	return engine.SearchResult{Move: m.String(), Score: score, Depth: depth, Nodes: nodes}, nil
}
