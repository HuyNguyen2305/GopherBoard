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
	Name  string       `bson:"name" json:"name"`
	Color engine.Color `bson:"color" json:"color"`
	IsAI  bool         `bson:"isAI" json:"isAI"`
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
