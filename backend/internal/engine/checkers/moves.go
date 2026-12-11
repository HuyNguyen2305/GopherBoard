package checkers

import (
	"strconv"
	"strings"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// Move is a path of square indexes. A simple move has two entries; a jump
// sequence has one entry per landing square.
type Move struct {
	Path     []int
	Captures []int
}

// String uses standard notation with 1-based squares: "9-13" or "9x18x27".
func (m Move) String() string {
	sep := "-"
	if len(m.Captures) > 0 {
		sep = "x"
	}
	parts := make([]string, len(m.Path))
	for i, sq := range m.Path {
		parts[i] = strconv.Itoa(sq + 1)
	}
	return strings.Join(parts, sep)
}

// directions returns the row steps a piece may move in.
func directions(p Piece) []int {
	switch p {
	case BlackMan:
		return []int{1}
	case WhiteMan:
		return []int{-1}
	default:
		return []int{-1, 1}
	}
}

func promotes(p Piece, sq int) bool {
	r, _ := rowCol(sq)
	return (p == BlackMan && r == 7) || (p == WhiteMan && r == 0)
}

// LegalMoves returns every legal move for the side to move. If any capture is
// available, only captures are legal (and each capture runs to the end of its
// jump sequence).
func (b Board) LegalMoves() []Move {
	var jumps, steps []Move
	for sq, p := range b.Squares {
		if p == Empty || p.Color() != b.Turn {
			continue
		}
		jumps = append(jumps, b.jumpsFrom(sq, p, []int{sq}, nil)...)
		if len(jumps) == 0 {
			steps = append(steps, b.stepsFrom(sq, p)...)
		}
	}
	if len(jumps) > 0 {
		return jumps
	}
	return steps
}

func (b Board) stepsFrom(sq int, p Piece) []Move {
	var out []Move
	r, c := rowCol(sq)
	for _, dr := range directions(p) {
		for _, dc := range []int{-1, 1} {
			to := index(r+dr, c+dc)
			if to >= 0 && b.Squares[to] == Empty {
				out = append(out, Move{Path: []int{sq, to}})
			}
		}
	}
	return out
}

// jumpsFrom explores multi-jumps recursively. b is a copy, so we can mutate it
// freely as we walk the jump tree.
func (b Board) jumpsFrom(sq int, p Piece, path, caps []int) []Move {
	var out []Move
	r, c := rowCol(sq)
	for _, dr := range directions(p) {
		for _, dc := range []int{-1, 1} {
			over := index(r+dr, c+dc)
			to := index(r+2*dr, c+2*dc)
			if over < 0 || to < 0 || b.Squares[to] != Empty {
				continue
			}
			victim := b.Squares[over]
			if victim == Empty || victim.Color() == p.Color() {
				continue
			}
			next := b
			next.Squares[sq] = Empty
			next.Squares[over] = Empty
			next.Squares[to] = p
			newPath := append(append([]int{}, path...), to)
			newCaps := append(append([]int{}, caps...), over)
			// Crowning ends the move in English draughts.
			if promotes(p, to) {
				out = append(out, Move{Path: newPath, Captures: newCaps})
				continue
			}
			more := next.jumpsFrom(to, p, newPath, newCaps)
			if len(more) == 0 {
				out = append(out, Move{Path: newPath, Captures: newCaps})
			} else {
				out = append(out, more...)
			}
		}
	}
	return out
}

// Apply returns a new board with m played. The receiver is not changed.
func (b Board) Apply(m Move) Board {
	from, to := m.Path[0], m.Path[len(m.Path)-1]
	p := b.Squares[from]
	b.Squares[from] = Empty
	for _, c := range m.Captures {
		b.Squares[c] = Empty
	}
	if promotes(p, to) {
		if p == BlackMan {
			p = BlackKing
		} else {
			p = WhiteKing
		}
	}
	b.Squares[to] = p
	b.Turn = b.Turn.Opposite()
	return b
}

// Status: the side to move loses if it has no legal moves.
func (b Board) Status() engine.Status {
	if len(b.LegalMoves()) > 0 {
		return engine.StatusOngoing
	}
	if b.Turn == engine.Black {
		return engine.StatusWhiteWon
	}
	return engine.StatusBlackWon
}
