// Package connect4 implements Connect Four: 7 columns, 6 rows, two players who
// drop discs, and the first to line up four wins.
//
// Position string: "<w|b>:<42 chars>" where w or b is the side to move and the
// 42 characters read like the picture: top row first, left to right, '.' empty,
// 'w' and 'b' discs. White moves first. A move is the column, "1" to "7".
package connect4

import (
	"fmt"
	"math/bits"
	"strings"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

const (
	Cols = 7
	Rows = 6
)

// Board is a value type: copy it freely, never share it between goroutines.
// Each column is 7 bits wide (6 rows and a spare bit that stops lines wrapping
// into the next column), so "four in a row" is a few shifts and ANDs.
type Board struct {
	stones [2]uint64 // 0 = white, 1 = black; bit col*7+row, row 0 at the bottom
	height [Cols]uint8
	Turn   engine.Color
	played uint8
}

func NewBoard() Board { return Board{Turn: engine.White} }

func idx(c engine.Color) int {
	if c == engine.White {
		return 0
	}
	return 1
}

func bit(col, row int) uint64 { return 1 << (col*7 + row) }

// Parse reads a position string and checks it could really arise in a game.
func Parse(pos string) (Board, error) {
	b := Board{}
	side, grid, ok := strings.Cut(pos, ":")
	if !ok || len(side) != 1 || len(grid) != Cols*Rows {
		return b, fmt.Errorf("connect4: bad position %q", pos)
	}
	switch side {
	case "w":
		b.Turn = engine.White
	case "b":
		b.Turn = engine.Black
	default:
		return b, fmt.Errorf("connect4: bad side %q", side)
	}
	for row := 0; row < Rows; row++ { // bottom up, so a floating disc is noticed
		for col := 0; col < Cols; col++ {
			ch := grid[(Rows-1-row)*Cols+col]
			switch ch {
			case '.':
			case 'w', 'b':
				// Discs fall: a disc needs one below it (or the floor), so a column fills bottom-up.
				if int(b.height[col]) != row {
					return b, fmt.Errorf("connect4: floating disc in column %d", col+1)
				}
				b.stones[map[byte]int{'w': 0, 'b': 1}[ch]] |= bit(col, row)
				b.height[col]++
				b.played++
			default:
				return b, fmt.Errorf("connect4: bad square %q", ch)
			}
		}
	}
	w, k := bits.OnesCount64(b.stones[0]), bits.OnesCount64(b.stones[1])
	// White moves first, so white has the same number of discs as black or one more.
	if (w == k && b.Turn != engine.White) || (w == k+1 && b.Turn != engine.Black) || w < k || w > k+1 {
		return b, fmt.Errorf("connect4: %d white and %d black discs do not match %s to move", w, k, b.Turn)
	}
	return b, nil
}

func (b Board) String() string {
	var sb strings.Builder
	sb.WriteString(map[engine.Color]string{engine.White: "w", engine.Black: "b"}[b.Turn])
	sb.WriteByte(':')
	for row := Rows - 1; row >= 0; row-- {
		for col := 0; col < Cols; col++ {
			switch {
			case b.stones[0]&bit(col, row) != 0:
				sb.WriteByte('w')
			case b.stones[1]&bit(col, row) != 0:
				sb.WriteByte('b')
			default:
				sb.WriteByte('.')
			}
		}
	}
	return sb.String()
}

// wins reports whether a set of discs contains four in a row (vertical,
// horizontal and both diagonals: shifts of 1, 7, 6 and 8 bits).
func wins(s uint64) bool {
	for _, d := range [...]uint{1, 7, 6, 8} {
		m := s & (s >> d)
		if m&(m>>(2*d)) != 0 {
			return true
		}
	}
	return false
}

func (b Board) full() bool { return b.played == Cols*Rows }

// Open lists the columns (0-based) that still have room.
func (b Board) open(col int) bool { return b.height[col] < Rows }

// Play drops the side to move's disc in column col (0-based); it must be open.
func (b Board) Play(col int) Board {
	b.stones[idx(b.Turn)] |= bit(col, int(b.height[col]))
	b.height[col]++
	b.played++
	b.Turn = b.Turn.Opposite()
	return b
}

func (b Board) Status() engine.Status {
	switch {
	case wins(b.stones[0]):
		return engine.StatusWhiteWon
	case wins(b.stones[1]):
		return engine.StatusBlackWon
	case b.full():
		return engine.StatusDraw
	}
	return engine.StatusOngoing
}

// LegalMoves returns the open columns, 0-based, left to right; none once the game is over.
func (b Board) LegalMoves() []int {
	if b.Status() != engine.StatusOngoing {
		return nil
	}
	var out []int
	for c := 0; c < Cols; c++ {
		if b.open(c) {
			out = append(out, c)
		}
	}
	return out
}
