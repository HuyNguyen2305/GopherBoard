// Package store persists games. There are two implementations: MongoDB for
// real use and an in-memory map for tests and for running without a database.
package store

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

var ErrNotFound = errors.New("game not found")

// Player is one side of a game.
type Player struct {
	Name     string       `bson:"name" json:"name"`
	Color    engine.Color `bson:"color" json:"color"`
	IsAI     bool         `bson:"isAI" json:"isAI"`
	UserID   string       `bson:"userId,omitempty" json:"userId,omitempty"`     // the account sitting here, if any
	Open     bool         `bson:"open,omitempty" json:"open,omitempty"`         // a chair kept for an invited friend who has not accepted yet
	Invited  string       `bson:"invited,omitempty" json:"invited,omitempty"`   // the user id the chair is kept for
	Declined bool         `bson:"declined,omitempty" json:"declined,omitempty"` // the invited friend said no
	Token    string       `bson:"token,omitempty" json:"-"`                     // the seat's secret; never sent to browsers
}

// MoveRecord is one entry of the moves array.
type MoveRecord struct {
	Move  string       `bson:"move" json:"move"`
	By    engine.Color `bson:"by" json:"by"`
	Score *int         `bson:"score,omitempty" json:"score,omitempty"` // AI's evaluation, if any
	At    time.Time    `bson:"at" json:"at"`
}

// Game is one MongoDB document per game.
type Game struct {
	ID        string          `bson:"_id" json:"id"`
	Type      engine.GameType `bson:"type" json:"type"`
	Players   []Player        `bson:"players" json:"players"`
	Moves     []MoveRecord    `bson:"moves" json:"moves"`
	Position  string          `bson:"position" json:"position"` // FEN for chess
	Turn      engine.Color    `bson:"turn" json:"turn"`
	Status    engine.Status   `bson:"status" json:"status"`
	Elo       int             `bson:"elo,omitempty" json:"elo,omitempty"` // the AI's strength; 0 = full
	Thinking  bool            `bson:"thinking" json:"thinking"`           // AI is searching
	CreatedAt time.Time       `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time       `bson:"updatedAt" json:"updatedAt"`
}

// Clone returns a deep copy, so callers never share slices across goroutines.
func (g *Game) Clone() *Game {
	c := *g
	// slices.Clone keeps an empty slice empty (not nil), so JSON stays [] and
	// the frontend never sees "moves": null.
	c.Players = slices.Clone(g.Players)
	c.Moves = slices.Clone(g.Moves)
	return &c
}

// HasOpenSeat reports whether the game is still waiting for a friend to join.
func (g *Game) HasOpenSeat() bool {
	for _, p := range g.Players {
		if p.Open {
			return true
		}
	}
	return false
}

// HasDeclined reports whether an invited friend turned the invitation down.
func (g *Game) HasDeclined() bool {
	for _, p := range g.Players {
		if p.Declined {
			return true
		}
	}
	return false
}

// Humans counts the seats held by people (joined or still open).
func (g *Game) Humans() int {
	n := 0
	for _, p := range g.Players {
		if !p.IsAI {
			n++
		}
	}
	return n
}

// IsAI reports whether the player with colour c is the computer.
func (g *Game) IsAI(c engine.Color) bool {
	for _, p := range g.Players {
		if p.Color == c {
			return p.IsAI
		}
	}
	return false
}

// IsAITurn reports whether the side to move is the computer.
func (g *Game) IsAITurn() bool { return g.IsAI(g.Turn) }

// AIColor returns the color the AI plays, or "" if no AI is in the game.
func (g *Game) AIColor() engine.Color {
	for _, p := range g.Players {
		if p.IsAI {
			return p.Color
		}
	}
	return ""
}

// Store is implemented by MongoStore and MemoryStore.
type Store interface {
	Create(ctx context.Context, g *Game) error
	Get(ctx context.Context, id string) (*Game, error)
	Update(ctx context.Context, g *Game) error
	List(ctx context.Context, limit int) ([]*Game, error)
}
