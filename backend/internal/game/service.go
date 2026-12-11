// Package game holds the game logic that sits between the HTTP API and the
// engines: creating games, validating human moves and running the AI.
package game

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

var (
	ErrUnknownType = errors.New("unknown game type")
	ErrNotYourTurn = errors.New("not your turn")
	ErrGameOver    = errors.New("game is over")
)

// Service is safe for concurrent use by many request goroutines.
type Service struct {
	engines   map[engine.GameType]engine.Engine
	store     store.Store
	hub       *Hub
	aiTimeout time.Duration
	aiDelay   time.Duration // the AI never answers sooner than this after the human's move

	advMu sync.Mutex
	adv   map[string]*advice // game ID -> the human's move scores for the current position

	locks sync.Map      // game ID -> *sync.Mutex: serialises writes per game
	aiSem chan struct{} // caps how many AI searches run at the same time
	wg    sync.WaitGroup
}

type Config struct {
	AITimeout       time.Duration
	AIDelay         time.Duration
	MaxConcurrentAI int
}

func NewService(st store.Store, hub *Hub, cfg Config, engines ...engine.Engine) *Service {
	s := &Service{
		engines:   map[engine.GameType]engine.Engine{},
		store:     st,
		hub:       hub,
		aiTimeout: cfg.AITimeout,
		aiDelay:   cfg.AIDelay,
		adv:       map[string]*advice{},
		aiSem:     make(chan struct{}, max(1, cfg.MaxConcurrentAI)), // 0 would block every AI forever
	}
	for _, e := range engines {
		s.engines[e.Type()] = e
	}
	return s
}

func (s *Service) Hub() *Hub { return s.hub }

func (s *Service) lock(id string) func() {
	m, _ := s.locks.LoadOrStore(id, &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) Engine(t engine.GameType) (engine.Engine, error) {
	e, ok := s.engines[t]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownType, t)
	}
	return e, nil
}

// Create starts a game of human vs AI. If the AI moves first, its search
// starts in the background straight away.
func (s *Service) Create(ctx context.Context, t engine.GameType, humanColor engine.Color, humanName string, elo int) (*store.Game, error) {
	e, err := s.Engine(t)
	if err != nil {
		return nil, err
	}
	if humanColor != engine.White && humanColor != engine.Black {
		humanColor = engine.White
	}
	if humanName == "" {
		humanName = "You"
	}
	if elo >= engine.MaxElo {
		elo = 0 // the top of the scale is just full strength
	} else if elo > 0 {
		elo = max(elo, engine.LowestElo)
	}
	pos := e.StartPosition()
	turn, _ := e.SideToMove(pos)
	now := time.Now().UTC()
	g := &store.Game{
		ID:   bson.NewObjectID().Hex(),
		Type: t,
		Elo:  elo,
		Players: []store.Player{
			{Name: humanName, Color: humanColor},
			{Name: "AI", Color: humanColor.Opposite(), IsAI: true},
		},
		Moves:     []store.MoveRecord{},
		Position:  pos,
		Turn:      turn,
		Status:    engine.StatusOngoing,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if turn == g.AIColor() {
		g.Thinking = true
	}
	if err := s.store.Create(ctx, g); err != nil {
		return nil, err
	}
	if g.Thinking {
		s.startAI(g.ID)
	}
	return g, nil
}

func (s *Service) Get(ctx context.Context, id string) (*store.Game, error) {
	return s.store.Get(ctx, id)
}

func (s *Service) List(ctx context.Context, limit int) ([]*store.Game, error) {
	return s.store.List(ctx, limit)
}

func (s *Service) LegalMoves(ctx context.Context, id string) ([]string, error) {
	g, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	e, err := s.Engine(g.Type)
	if err != nil {
		return nil, err
	}
	return e.LegalMoves(g.Position)
}

// Move plays a human move and, if the game goes on, kicks off the AI reply in
// its own goroutine. The HTTP request returns at once; the AI's move reaches
// the browser over the WebSocket.
func (s *Service) Move(ctx context.Context, id, move string) (*store.Game, error) {
	unlock := s.lock(id)
	defer unlock()

	g, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if g.Status != engine.StatusOngoing {
		return nil, ErrGameOver
	}
	s.cancelAdvice(id) // the position is about to change
	if g.Turn == g.AIColor() {
		return nil, ErrNotYourTurn
	}
	if err := s.apply(g, move, nil); err != nil {
		return nil, err
	}
	g.Thinking = g.Status == engine.StatusOngoing && g.Turn == g.AIColor()
	if err := s.store.Update(ctx, g); err != nil {
		return nil, err
	}
	s.hub.Publish(g)
	if g.Thinking {
		s.startAI(g.ID)
	}
	return g, nil
}

// apply validates and plays a move on g in memory.
func (s *Service) apply(g *store.Game, move string, score *int) error {
	e, err := s.Engine(g.Type)
	if err != nil {
		return err
	}
	next, err := e.Apply(g.Position, move)
	if err != nil {
		return err
	}
	status, err := e.Status(next)
	if err != nil {
		return err
	}
	turn, err := e.SideToMove(next)
	if err != nil {
		return err
	}
	g.Moves = append(g.Moves, store.MoveRecord{Move: move, By: g.Turn, Score: score, At: time.Now().UTC()})
	g.Position, g.Turn, g.Status = next, turn, status
	g.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *Service) startAI(id string) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		if err := s.playAI(id); err != nil {
			log.Printf("ai move for game %s: %v", id, err)
		}
	}()
}

// playAI runs the search WITHOUT holding the game lock (searches take
// seconds), then re-locks and checks the position did not change before
// saving the move.
func (s *Service) playAI(id string) error {
	s.aiSem <- struct{}{} // wait for a free AI slot
	defer func() { <-s.aiSem }()

	ctx, cancel := context.WithTimeout(context.Background(), s.aiTimeout+5*time.Second)
	defer cancel()

	g, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if g.Status != engine.StatusOngoing || g.Turn != g.AIColor() {
		return nil
	}
	e, err := s.Engine(g.Type)
	if err != nil {
		return err
	}

	searchCtx, searchCancel := context.WithTimeout(ctx, s.aiTimeout)
	defer searchCancel()
	start := time.Now()
	res, searchErr := e.BestMove(engine.WithElo(searchCtx, g.Elo), g.Position)
	// Answer about aiDelay after the human's move, not instantly and not late.
	if wait := s.aiDelay - time.Since(start); wait > 0 {
		select {
		case <-time.After(wait):
		case <-ctx.Done():
		}
	}

	unlock := s.lock(id)
	defer unlock()
	cur, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if cur.Position != g.Position {
		return nil // someone else changed the game meanwhile
	}
	cur.Thinking = false
	// A search that ran out of time must not leave the game stuck on the AI's
	// turn: play the first legal move instead. Other errors (e.g. no Stockfish)
	// are still reported.
	if errors.Is(searchErr, context.DeadlineExceeded) {
		if moves, err := e.LegalMoves(cur.Position); err == nil && len(moves) > 0 {
			log.Printf("game %s: AI search timed out, playing fallback move %s", id, moves[0])
			res, searchErr = engine.SearchResult{Move: moves[0]}, nil
		}
	}
	if searchErr != nil {
		_ = s.store.Update(ctx, cur)
		s.hub.Publish(cur)
		return searchErr
	}
	log.Printf("game %s: %s AI played %s (score %d, depth %d, %d nodes, %s)",
		id, g.Type, res.Move, res.Score, res.Depth, res.Nodes, time.Since(start).Round(time.Millisecond))
	score := res.Score
	if err := s.apply(cur, res.Move, &score); err != nil {
		return err
	}
	if err := s.store.Update(ctx, cur); err != nil {
		return err
	}
	s.hub.Publish(cur)
	s.EnsureAdvice(cur) // the human's turn: start scoring their options
	return nil
}

// advice holds the scores of the human's possible moves for one position.
type advice struct {
	position string
	cancel   context.CancelFunc
	latest   Thinking // guarded by Service.advMu
}

// adviceTimeout bounds how long one position's options are scored for.
const adviceTimeout = 8 * time.Second

// EnsureAdvice starts scoring every move the human could play in g, in
// parallel goroutines, publishing each score as it finishes. It does nothing
// when it is not the human's turn, the engine can't advise, or the same
// position is already being scored, so it is safe to call whenever a client
// connects or a move has been played.
func (s *Service) EnsureAdvice(g *store.Game) {
	if g.Status != engine.StatusOngoing || g.Turn == g.AIColor() {
		return
	}
	e, err := s.Engine(g.Type)
	if err != nil {
		return
	}
	advisor, ok := e.(engine.Advisor)
	if !ok {
		return
	}
	moves, err := e.LegalMoves(g.Position)
	if err != nil {
		return
	}

	s.advMu.Lock()
	defer s.advMu.Unlock()
	old := s.adv[g.ID]
	if old != nil && old.position == g.Position {
		return
	}
	if old != nil {
		old.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), adviceTimeout)
	a := &advice{position: g.Position, cancel: cancel}
	s.adv[g.ID] = a
	var scored []engine.Candidate // only touched by the engine's single collector goroutine
	ctx = engine.WithProgress(ctx, func(c engine.Candidate) {
		scored = append(scored, c)
		slices.SortFunc(scored, func(x, y engine.Candidate) int { return y.Score - x.Score })
		t := Thinking{Position: g.Position, Total: len(moves), Candidates: slices.Clone(scored)}
		s.advMu.Lock()
		a.latest = t
		s.advMu.Unlock()
		s.hub.PublishThinking(g.ID, t)
	})
	pos := g.Position
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer cancel()
		select {
		case s.aiSem <- struct{}{}: // share the AI's concurrency cap
			defer func() { <-s.aiSem }()
		case <-ctx.Done():
			return
		}
		_ = advisor.Advise(ctx, pos) // cancelled or timed out: the scores so far stand
	}()
}

// cancelAdvice stops scoring a game's options (the human has moved).
func (s *Service) cancelAdvice(id string) {
	s.advMu.Lock()
	defer s.advMu.Unlock()
	if a := s.adv[id]; a != nil {
		a.cancel()
	}
}

// LatestThinking returns the scores gathered so far for g's current position,
// for a client that connects part-way through.
func (s *Service) LatestThinking(g *store.Game) (Thinking, bool) {
	s.advMu.Lock()
	defer s.advMu.Unlock()
	a := s.adv[g.ID]
	if a == nil || a.position != g.Position || len(a.latest.Candidates) == 0 {
		return Thinking{}, false
	}
	return a.latest, true
}

// Resume restarts the AI for games that were mid-search when the server last
// stopped (their stored Thinking flag is still set). Call it once at startup.
func (s *Service) Resume(ctx context.Context) error {
	games, err := s.store.List(ctx, 0)
	if err != nil {
		return err
	}
	for _, g := range games {
		if g.Thinking && g.Status == engine.StatusOngoing {
			s.startAI(g.ID)
		}
	}
	return nil
}

// Wait blocks until every running AI goroutine has finished. Used on shutdown.
func (s *Service) Wait() { s.wg.Wait() }
