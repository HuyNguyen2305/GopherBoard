// Package checkers implements English draughts (8x8, men move forward,
// captures are mandatory, multi-jumps, a man that reaches the far row is
// crowned and its move ends there).
package checkers

import (
	"fmt"
	"strings"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// Piece values. The zero value is an empty square.
type Piece int8

const (
	Empty Piece = iota
	BlackMan
	BlackKing
	WhiteMan
	WhiteKing
)

func (p Piece) Color() engine.Color {
	if p == BlackMan || p == BlackKing {
		return engine.Black
	}
	return engine.White
}

// Board only stores the 32 dark squares. Square i (0..31) is shown to users as
// i+1, the standard checkers numbering. Row 0 is the top of the board, where
// Black starts; Black moves down, White moves up, Black moves first.
//
// Board is an array, not a slice, so assigning it copies it. That is what lets
// the concurrent search hand each goroutine its own board without locks.
type Board struct {
	Squares [32]Piece
	Turn    engine.Color
}

// rowCol converts a square index to board coordinates.
func rowCol(i int) (int, int) {
	r := i / 4
	c := (i%4)*2 + 1
	if r%2 == 1 {
		c--
	}
	return r, c
}

// index converts coordinates back to a square index, or -1 if the square is
// off the board or light.
func index(r, c int) int {
	if r < 0 || r > 7 || c < 0 || c > 7 || (r+c)%2 == 0 {
		return -1
	}
	return r*4 + c/2
}

// NewBoard returns the starting position.
func NewBoard() Board {
	var b Board
	for i := 0; i < 12; i++ {
		b.Squares[i] = BlackMan
	}
	for i := 20; i < 32; i++ {
		b.Squares[i] = WhiteMan
	}
	b.Turn = engine.Black
	return b
}

var pieceChars = map[Piece]byte{Empty: '.', BlackMan: 'b', BlackKing: 'B', WhiteMan: 'w', WhiteKing: 'W'}

// String encodes the board as "<turn>:<32 squares>", e.g. "b:bbbbbbbbbbbb........wwwwwwwwwwww".
// This is the position string stored in MongoDB and sent to the client.
func (b Board) String() string {
	var sb strings.Builder
	sb.WriteByte(b.Turn[0])
	sb.WriteByte(':')
	for _, p := range b.Squares {
		sb.WriteByte(pieceChars[p])
	}
	return sb.String()
}

// Parse decodes a position produced by String.
func Parse(s string) (Board, error) {
	var b Board
	if len(s) != 34 || s[1] != ':' {
		return b, fmt.Errorf("checkers: bad position %q", s)
	}
	switch s[0] {
	case 'b':
		b.Turn = engine.Black
	case 'w':
		b.Turn = engine.White
	default:
		return b, fmt.Errorf("checkers: bad side to move %q", s[0])
	}
	for i := 0; i < 32; i++ {
		switch s[2+i] {
		case '.':
			b.Squares[i] = Empty
		case 'b':
			b.Squares[i] = BlackMan
		case 'B':
			b.Squares[i] = BlackKing
		case 'w':
			b.Squares[i] = WhiteMan
		case 'W':
			b.Squares[i] = WhiteKing
		default:
			return b, fmt.Errorf("checkers: bad square %q", s[2+i])
		}
	}
	return b, nil
}
