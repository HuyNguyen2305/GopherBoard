// Package api exposes the game service over REST (Gin) and WebSocket
// (coder/websocket).
package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/game"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

type Server struct {
	svc            *game.Service
	allowedOrigins []string
}

// NewRouter wires every route. Gin gives each request its own *gin.Context;
// never pass that context into a goroutine that outlives the request (use
// c.Request.Context() or copy what you need, as the handlers below do).
func NewRouter(svc *game.Service, allowedOrigins []string) *gin.Engine {
	s := &Server{svc: svc, allowedOrigins: allowedOrigins}
	r := gin.Default()
	// No request here needs more than a few hundred bytes of JSON.
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<10)
	})
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	api := r.Group("/api")
	api.GET("/games", s.listGames)
	api.POST("/games", s.createGame)
	api.GET("/games/:id", s.getGame)
	api.GET("/games/:id/legal-moves", s.legalMoves)
	api.POST("/games/:id/moves", s.makeMove)
	api.GET("/games/:id/ws", s.watchGame)
	return r
}

type createGameRequest struct {
	Type       engine.GameType `json:"type" binding:"required,oneof=chess checkers"`
	HumanColor engine.Color    `json:"humanColor"`
	Name       string          `json:"name" binding:"max=40"`
	Elo        int             `json:"elo" binding:"min=0,max=3190"` // 0 = full strength
}

func (s *Server) createGame(c *gin.Context) {
	var req createGameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	g, err := s.svc.Create(c.Request.Context(), req.Type, req.HumanColor, req.Name, req.Elo)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, g)
}

func (s *Server) listGames(c *gin.Context) {
	games, err := s.svc.List(c.Request.Context(), 50)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, games)
}

func (s *Server) getGame(c *gin.Context) {
	g, err := s.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, g)
}

func (s *Server) legalMoves(c *gin.Context) {
	moves, err := s.svc.LegalMoves(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"moves": moves})
}

type moveRequest struct {
	Move string `json:"move" binding:"required,max=64"`
}

func (s *Server) makeMove(c *gin.Context) {
	var req moveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	g, err := s.svc.Move(c.Request.Context(), c.Param("id"), req.Move)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, g)
}

func writeError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, store.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, engine.ErrIllegalMove), errors.Is(err, game.ErrUnknownType):
		status = http.StatusBadRequest
	case errors.Is(err, game.ErrNotYourTurn), errors.Is(err, game.ErrGameOver):
		status = http.StatusConflict
	}
	c.JSON(status, gin.H{"error": err.Error()})
}
