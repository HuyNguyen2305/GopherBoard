package api

import (
	"context"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"
)

// watchGame upgrades to a WebSocket and streams the full game state every
// time it changes. The socket is server -> client only; moves go through
// POST /moves so validation lives in one place.
func (s *Server) watchGame(c *gin.Context) {
	id := c.Param("id")
	// Subscribe BEFORE reading the game, so an update published in between is
	// queued on the channel instead of being lost.
	updates, unsubscribe := s.svc.Hub().Subscribe(id)
	defer unsubscribe()
	g, err := s.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}

	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{
		OriginPatterns: s.allowedOrigins,
	})
	if err != nil {
		return // Accept already wrote the HTTP error
	}
	defer conn.CloseNow()

	// CloseRead starts a goroutine that reads (and discards) client frames and
	// cancels ctx when the client goes away.
	ctx := conn.CloseRead(c.Request.Context())

	write := func(v any) error {
		wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		return wsjson.Write(wctx, conn, v)
	}
	if err := write(g); err != nil {
		return
	}
	// Show the human their options: start scoring them if nobody has, and
	// catch this client up on what is already scored.
	s.svc.EnsureAdvice(g)
	if t, ok := s.svc.LatestThinking(g); ok && write(t) != nil {
		return
	}

	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case g, ok := <-updates:
			if !ok || write(g) != nil {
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
