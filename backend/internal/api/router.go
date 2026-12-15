// Package api exposes the game service over REST (Gin) and WebSocket
// (coder/websocket).
package api

import (
	"errors"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/game"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/matchmaker"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/social"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

type Server struct {
	svc            *game.Service
	soc            *social.Service
	mm             *matchmaker.Matcher
	allowedOrigins []string
}

// NewRouter wires every route. Gin gives each request its own *gin.Context;
// never pass that context into a goroutine that outlives the request (use
// c.Request.Context() or copy what you need, as the handlers below do).
func NewRouter(svc *game.Service, soc *social.Service, mm *matchmaker.Matcher, allowedOrigins []string) *gin.Engine {
	s := &Server{svc: svc, soc: soc, mm: mm, allowedOrigins: allowedOrigins}
	r := gin.Default()
	// No request here needs more than a few hundred bytes of JSON.
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<10)
	})
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	api := r.Group("/api")
	api.POST("/games", s.createGame)
	api.GET("/games/:id", s.getGame)
	api.GET("/games/:id/legal-moves", s.legalMoves)
	api.POST("/games/:id/moves", s.makeMove)
	api.GET("/games/:id/ws", s.watchGame)

	slow := authLimit() // password hashing is expensive on purpose: cap how often one address can ask for it
	api.POST("/auth/register", slow, s.register)
	api.POST("/auth/login", slow, s.login)
	api.POST("/auth/logout", s.logout)
	api.GET("/me", s.me)
	api.GET("/me/ws", s.meEvents)
	api.POST("/friends/request", s.friendRequest)
	api.POST("/friends/respond", s.friendRespond)
	api.DELETE("/friends/:id", s.unfriend)
	api.POST("/invites/:gameId/respond", s.inviteRespond)
	api.POST("/queue", s.queueJoin)
	api.DELETE("/queue", s.queueLeave)
	return r
}

type createGameRequest struct {
	Type       engine.GameType `json:"type" binding:"required,oneof=chess checkers parcheesi dominoes connect4 estates"`
	HumanColor engine.Color    `json:"humanColor"`
	Name       string          `json:"name" binding:"max=40"`
	Elo        int             `json:"elo" binding:"min=0,max=3190"`       // 0 = full strength
	Opponents  int             `json:"opponents" binding:"min=0,max=3"`    // parcheesi, dominoes, estates: 1 to 3 AIs
	Invite     []string        `json:"invite" binding:"max=3,dive,max=40"` // ids of friends to invite
}

func (s *Server) createGame(c *gin.Context) {
	var req createGameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx := c.Request.Context()
	uid := s.userID(c)
	o := game.CreateOpts{Type: req.Type, Color: req.HumanColor, HostName: req.Name, HostUser: uid, Elo: req.Elo, Opponents: req.Opponents}
	var host *social.User
	if uid != "" {
		host, _ = s.soc.User(ctx, uid)
		if host != nil {
			o.HostName = host.Username
		}
	}
	if len(req.Invite) > 0 {
		if host == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "sign in to invite friends"})
			return
		}
		for _, id := range req.Invite {
			f, err := s.soc.User(ctx, id)
			if err != nil || id == uid || !s.soc.AreFriends(ctx, uid, id) || slices.ContainsFunc(o.Invite, func(g game.Guest) bool { return g.UserID == id }) {
				writeError(c, social.ErrNotFriends)
				return
			}
			o.Invite = append(o.Invite, game.Guest{UserID: id, Name: f.Username})
		}
	}
	g, token, err := s.svc.Create(ctx, o)
	if err != nil {
		writeError(c, err)
		return
	}
	for _, in := range o.Invite {
		if err := s.soc.AddInvite(ctx, in.UserID, social.Invite{GameID: g.ID, Type: string(g.Type), FromID: uid, FromName: host.Username, At: time.Now().UTC()}); err != nil {
			log.Printf("invite %s to game %s: %v", in.Name, g.ID, err)
			writeError(c, err)
			return
		}
	}
	you := req.HumanColor
	for _, p := range g.Players { // the colour the server really gave the host
		if p.Token == token {
			you = p.Color
		}
	}
	c.JSON(http.StatusCreated, seated{s.svc.ViewFor(g, token, uid), token, you})
}

// seated is a game plus the seat the caller now holds: the colour and the
// secret to send back with every move.
type seated struct {
	*store.Game
	Token string       `json:"token"`
	You   engine.Color `json:"you"`
}

func (s *Server) getGame(c *gin.Context) {
	g, err := s.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, s.svc.ViewFor(g, c.GetHeader("X-Player-Token"), s.userID(c)))
}

func (s *Server) legalMoves(c *gin.Context) {
	moves, err := s.svc.LegalMoves(c.Request.Context(), c.Param("id"), c.GetHeader("X-Player-Token"), s.userID(c))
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
	g, err := s.svc.Move(c.Request.Context(), c.Param("id"), c.GetHeader("X-Player-Token"), s.userID(c), req.Move)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, s.svc.ViewFor(g, c.GetHeader("X-Player-Token"), s.userID(c)))
}

func writeError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, social.ErrNoUser), errors.Is(err, social.ErrNoRequest), errors.Is(err, social.ErrNoInvite):
		status = http.StatusNotFound
	case errors.Is(err, social.ErrBadLogin):
		status = http.StatusUnauthorized
	case errors.Is(err, social.ErrTaken), errors.Is(err, social.ErrSelf), errors.Is(err, social.ErrAlready):
		status = http.StatusConflict
	case errors.Is(err, engine.ErrIllegalMove), errors.Is(err, game.ErrUnknownType), errors.Is(err, social.ErrBadName), errors.Is(err, social.ErrBadPassword):
		status = http.StatusBadRequest
	case errors.Is(err, game.ErrForbidden), errors.Is(err, social.ErrNotFriends):
		status = http.StatusForbidden
	case errors.Is(err, game.ErrTooManyGuests):
		status = http.StatusBadRequest
	case errors.Is(err, game.ErrNotYourTurn), errors.Is(err, game.ErrGameOver), errors.Is(err, game.ErrWaiting), errors.Is(err, game.ErrNoOpenSeat):
		status = http.StatusConflict
	}
	c.JSON(status, gin.H{"error": err.Error()})
}
