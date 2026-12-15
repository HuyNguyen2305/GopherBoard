package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/game"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/matchmaker"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/social"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

const cookieName = "gb_session"

// userID is the signed-in user's id from the session cookie, or "".
func (s *Server) userID(c *gin.Context) string {
	v, err := c.Cookie(cookieName)
	if err != nil {
		return ""
	}
	id, _ := s.soc.UserFromSession(v)
	return id
}

// needUser answers 401 and returns "" when nobody is signed in.
func (s *Server) needUser(c *gin.Context) string {
	id := s.userID(c)
	if id == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "sign in first"})
	}
	return id
}

func (s *Server) startSession(c *gin.Context, id string) {
	c.SetSameSite(http.SameSiteLaxMode)
	// HttpOnly: scripts cannot read it. Secure whenever the request came in over HTTPS (directly or via a proxy).
	secure := c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https"
	c.SetCookie(cookieName, s.soc.NewSession(id), 30*24*3600, "/", "", secure, true)
}

type credentials struct {
	Username string `json:"username" binding:"max=40"`
	Password string `json:"password" binding:"max=200"`
}

func (s *Server) enter(c *gin.Context, signUp bool) {
	var req credentials
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var u *social.User
	var err error
	if signUp {
		u, err = s.soc.Register(c.Request.Context(), req.Username, req.Password)
	} else {
		u, err = s.soc.Login(c.Request.Context(), req.Username, req.Password)
	}
	if err != nil {
		writeError(c, err)
		return
	}
	s.startSession(c, u.ID)
	me, err := s.soc.Me(c.Request.Context(), u.ID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, me)
}

func (s *Server) register(c *gin.Context) { s.enter(c, true) }
func (s *Server) login(c *gin.Context)    { s.enter(c, false) }

func (s *Server) logout(c *gin.Context) {
	c.SetCookie(cookieName, "", -1, "/", "", false, true)
	c.Status(http.StatusNoContent)
}

func (s *Server) me(c *gin.Context) {
	id := s.needUser(c)
	if id == "" {
		return
	}
	me, err := s.soc.Me(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, me)
}

// meEvents streams the signed-in user's events (new request, new invitation,
// a match found). The browser reloads /api/me on "changed". While it is open
// the user counts as online, which matchmaking relies on.
func (s *Server) meEvents(c *gin.Context) {
	id := s.needUser(c)
	if id == "" {
		return
	}
	events, unsubscribe := s.soc.Subscribe(id)
	defer unsubscribe()
	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{OriginPatterns: s.allowedOrigins})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx := conn.CloseRead(c.Request.Context())
	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case e := <-events:
			wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := wsjson.Write(wctx, conn, e)
			cancel()
			if err != nil {
				return
			}
		case <-ping.C:
			pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Ping(pctx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

type friendRequestBody struct {
	Username string `json:"username" binding:"required,max=40"`
}

func (s *Server) friendRequest(c *gin.Context) {
	id := s.needUser(c)
	var req friendRequestBody
	if id == "" || c.ShouldBindJSON(&req) != nil {
		return
	}
	if err := s.soc.Request(c.Request.Context(), id, req.Username); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type respondBody struct {
	UserID string `json:"userId"`
	Accept bool   `json:"accept"`
}

func (s *Server) friendRespond(c *gin.Context) {
	id := s.needUser(c)
	var req respondBody
	if id == "" || c.ShouldBindJSON(&req) != nil {
		return
	}
	if err := s.soc.Respond(c.Request.Context(), id, req.UserID, req.Accept); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) unfriend(c *gin.Context) {
	id := s.needUser(c)
	if id == "" {
		return
	}
	if err := s.soc.Unfriend(c.Request.Context(), id, c.Param("id")); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type inviteAnswer struct {
	Accept bool `json:"accept"`
}

// inviteRespond takes an invitation off the user's list and either sits them
// down at the game or tells the host they said no.
func (s *Server) inviteRespond(c *gin.Context) {
	id := s.needUser(c)
	var req inviteAnswer
	if id == "" || c.ShouldBindJSON(&req) != nil {
		return
	}
	ctx := c.Request.Context()
	gameID := c.Param("gameId")
	// The seat is taken first, so a failure leaves the invitation to try again.
	// A stale invitation (the game or its chair is gone) is cleared either way.
	var g *store.Game
	var err error
	if req.Accept {
		g, err = s.svc.Accept(ctx, gameID, id)
	} else {
		_, err = s.svc.Decline(ctx, gameID, id)
	}
	if err == nil || errors.Is(err, game.ErrNoOpenSeat) || errors.Is(err, store.ErrNotFound) {
		if terr := s.soc.TakeInvite(ctx, id, gameID); terr != nil && err == nil && !errors.Is(terr, social.ErrNoInvite) {
			log.Printf("invite %s for %s: %v", gameID, id, terr)
		}
	}
	if err != nil {
		writeError(c, err)
		return
	}
	if g != nil {
		c.JSON(http.StatusOK, s.svc.ViewFor(g, "", id))
		return
	}
	c.Status(http.StatusNoContent)
}

type queueBody struct {
	Game engine.GameType `json:"game" binding:"required,oneof=chess checkers connect4"`
}

func (s *Server) queueJoin(c *gin.Context) {
	id := s.needUser(c)
	var req queueBody
	if id == "" || c.ShouldBindJSON(&req) != nil {
		return
	}
	u, err := s.soc.User(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	s.mm.Join(req.Game, matchmaker.Entry{UserID: id, Name: u.Username})
	c.Status(http.StatusAccepted)
}

func (s *Server) queueLeave(c *gin.Context) {
	if id := s.needUser(c); id != "" {
		s.mm.Leave(id)
		c.Status(http.StatusNoContent)
	}
}

// OnMatch is what the matchmaker calls for each pair: it creates the game and
// tells both people over their event streams.
func OnMatch(svc *game.Service, soc *social.Service) func(matchmaker.Pair) {
	return func(p matchmaker.Pair) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		g, err := svc.CreateMatched(ctx, p.Game, game.Guest{UserID: p.A.UserID, Name: p.A.Name}, game.Guest{UserID: p.B.UserID, Name: p.B.Name})
		ev := social.Event{Type: "nomatch"} // the players are out of the queue: tell them, or they would wait forever
		if err != nil {
			log.Printf("match for %s and %s: %v", p.A.Name, p.B.Name, err)
		} else {
			ev = social.Event{Type: "match", GameID: g.ID}
		}
		for _, e := range []matchmaker.Entry{p.A, p.B} {
			soc.Notify(e.UserID, ev)
		}
	}
}
