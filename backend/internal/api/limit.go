package api

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	authBurst  = 10          // sign-in or sign-up attempts one address may make...
	authWindow = time.Minute // ...in this long
)

// authLimit returns middleware that answers 429 once one client address has made
// authBurst attempts inside authWindow. Counters live in this process's memory
// (shortcut: per server process and per address; use a shared store behind several servers).
func authLimit() gin.HandlerFunc {
	var mu sync.Mutex
	type window struct {
		start time.Time
		n     int
	}
	seen := map[string]*window{}
	var swept time.Time
	return func(c *gin.Context) {
		now := time.Now()
		mu.Lock()
		if now.Sub(swept) > authWindow { // forget windows that have run out, so the map cannot grow without bound
			swept = now
			for ip, w := range seen {
				if now.Sub(w.start) > authWindow {
					delete(seen, ip)
				}
			}
		}
		if w := seen[c.ClientIP()]; w != nil && now.Sub(w.start) > authWindow {
			delete(seen, c.ClientIP())
		}
		w := seen[c.ClientIP()]
		if w == nil {
			w = &window{start: now}
			seen[c.ClientIP()] = w
		}
		w.n++
		over := w.n > authBurst
		mu.Unlock()
		if over {
			c.Header("Retry-After", "60")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many attempts, wait a minute"})
		}
	}
}
