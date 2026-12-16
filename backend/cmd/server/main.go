// Command server runs the chess + checkers backend.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/api"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/checkers"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/connect4"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/dominoes"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/estates"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/parcheesi"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/stockfish"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/game"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/matchmaker"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/social"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return def
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// --- Storage -----------------------------------------------------------
	var st store.Store = store.NewMemoryStore()
	var users social.Store = social.NewMemoryStore()
	if uri := os.Getenv("MONGO_URI"); uri != "" {
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel() // one deadline covers both stores' setup
		ms, err := store.NewMongoStore(cctx, uri, env("MONGO_DB", "gopherboard"))
		if err != nil {
			log.Fatalf("mongo: %v", err)
		}
		defer ms.Close(context.Background())
		st = ms
		us, err := social.NewMongoStore(cctx, ms.Database())
		if err != nil {
			log.Fatalf("mongo users: %v", err)
		}
		users = us
		log.Printf("using MongoDB at %s", mongoHost(uri)) // never the whole URI: it holds the password
	} else {
		log.Printf("MONGO_URI not set: using in-memory store")
	}

	// --- Engines -----------------------------------------------------------
	poolSize := max(1, envInt("STOCKFISH_POOL", runtime.NumCPU()/2))
	chessEngine := &stockfish.Engine{Depth: envInt("STOCKFISH_DEPTH", 10)}
	sctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	pool, err := stockfish.NewPool(sctx, env("STOCKFISH_PATH", "stockfish"), poolSize, 1, envInt("STOCKFISH_HASH_MB", 32))
	cancel()
	if err != nil {
		log.Printf("WARNING: %v. Chess games will work but the AI cannot move.", err)
	} else {
		defer pool.Close()
		chessEngine.Pool = pool
		log.Printf("started %d stockfish processes", pool.Size())
	}
	checkersEngine := checkers.New(envInt("CHECKERS_MAX_DEPTH", 14))
	connect4Engine := connect4.New(envInt("CONNECT4_MAX_DEPTH", 8)) // the AI timeout usually stops it first; a lower cap makes it a friendlier opponent

	svc := game.NewService(st, game.NewHub(), game.Config{
		AITimeout:       time.Duration(envInt("AI_TIMEOUT_MS", 1000)) * time.Millisecond,
		AIDelay:         time.Duration(envInt("AI_DELAY_MS", 1000)) * time.Millisecond,
		MaxConcurrentAI: max(1, envInt("MAX_CONCURRENT_AI", runtime.NumCPU())),
	}, chessEngine, checkersEngine, parcheesi.New(), dominoes.New(), connect4Engine, estates.New())
	// Sessions are signed with SESSION_SECRET; without one, everyone is signed out whenever the server restarts.
	secret := []byte(os.Getenv("SESSION_SECRET"))
	if len(secret) == 0 {
		secret = make([]byte, 32)
		_, _ = rand.Read(secret)
		log.Printf("SESSION_SECRET not set: sign-ins last until the server restarts")
	}
	soc := social.NewService(users, secret)
	mm := matchmaker.New(ctx, soc.Online, api.OnMatch(svc, soc))
	if err := svc.Resume(ctx); err != nil {
		log.Printf("resume interrupted games: %v", err)
	}

	// --- HTTP --------------------------------------------------------------
	origins := strings.Split(env("ALLOWED_ORIGINS", "localhost:5173"), ",")
	srv := &http.Server{
		Addr:              env("BIND_ADDR", "localhost") + ":" + env("PORT", "8080"), // localhost: no login, so not open to the network
		Handler:           api.NewRouter(svc, soc, mm, origins),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Printf("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	svc.Wait() // let in-flight AI searches finish and save
}

// mongoHost is the host part of a connection string, safe to log.
func mongoHost(uri string) string {
	if u, err := url.Parse(uri); err == nil && u.Host != "" {
		return u.Host
	}
	return "(unparsed URI)"
}
