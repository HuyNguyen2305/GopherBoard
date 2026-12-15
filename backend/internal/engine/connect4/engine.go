package connect4

import (
	"context"
	"fmt"
	"strconv"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// Engine adapts the Connect Four rules and search to engine.Engine.
type Engine struct {
	MaxDepth int
}

func New(maxDepth int) *Engine { return &Engine{MaxDepth: maxDepth} }

var _ engine.Engine = (*Engine)(nil)

func (e *Engine) Type() engine.GameType { return engine.Connect4 }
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
	var out []string
	for _, c := range b.LegalMoves() {
		out = append(out, strconv.Itoa(c+1))
	}
	return out, nil
}

func (e *Engine) Apply(pos, move string) (string, error) {
	b, err := Parse(pos)
	if err != nil {
		return "", err
	}
	col, err := strconv.Atoi(move)
	if err != nil || col < 1 || col > Cols || !b.open(col-1) || b.Status() != engine.StatusOngoing {
		return "", fmt.Errorf("%w: %s", engine.ErrIllegalMove, move)
	}
	return b.Play(col - 1).String(), nil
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
	col, score, depth, nodes := SearchParallel(ctx, b, e.MaxDepth)
	if col < 0 {
		return engine.SearchResult{}, fmt.Errorf("connect4: no legal moves")
	}
	return engine.SearchResult{Move: strconv.Itoa(col + 1), Score: score, Depth: depth, Nodes: nodes}, nil
}
