// Package game holds the game logic that sits between the HTTP API and the
// engines: creating games, validating human moves and running the AI.
package game

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	mrand "math/rand/v2"
	"slices"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

var (
	ErrUnknownType   = errors.New("unknown game type")
	ErrNotYourTurn   = errors.New("not your turn")
	ErrGameOver      = errors.New("game is over")
	ErrForbidden     = errors.New("this seat is not yours")
	ErrWaiting       = errors.New("waiting for friends to join")
	ErrNoOpenSeat    = errors.New("no seat is open")
	ErrTooManyGuests = errors.New("more friends invited than there are seats")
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

// newToken makes the secret that proves a browser owns a seat.
func newToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // never fails on the platforms we run on
	return hex.EncodeToString(b)
}

// Guest is a friend invited to a game, or a person matched into one.
type Guest struct {
	UserID string
	Name   string
}

// CreateOpts says how a game is set up.
type CreateOpts struct {
	Type      engine.GameType
	Color     engine.Color // the host's colour
	HostName  string
	HostUser  string  // the host's account id, if signed in
	Elo       int     // the AI's strength (chess), 0 = full
	Opponents int     // AIs besides the host (Parcheesi)
	Invite    []Guest // friends to seat; their chairs wait until they accept
}

// Create starts a game for the host. Invited friends get a reserved chair and
// the game waits for them; every other seat is an AI. If the AI moves first, its
// search starts in the background straight away. It returns the host's secret.
func (s *Service) Create(ctx context.Context, o CreateOpts) (*store.Game, string, error) {
	e, err := s.Engine(o.Type)
	if err != nil {
		return nil, "", err
	}
	humanColor, elo := o.Color, o.Elo
	players := []store.Player{{Color: humanColor}, {Name: "AI", Color: humanColor.Opposite(), IsAI: true}}
	var start string
	if ms, ok := e.(engine.MultiSeat); ok {
		// More than two seats: the engine says who sits where.
		seats, err := ms.Seats(humanColor, o.Opponents+len(o.Invite))
		if err != nil {
			return nil, "", err
		}
		players = players[:0]
		for _, c := range seats {
			if c == humanColor {
				players = append(players, store.Player{Color: c})
			} else {
				players = append(players, store.Player{Name: "AI " + string(c), Color: c, IsAI: true})
			}
		}
		start = ms.StartPositionFor(seats)
	} else {
		if humanColor != engine.White && humanColor != engine.Black {
			humanColor = engine.White
		}
		players[0].Color, players[1].Color = humanColor, humanColor.Opposite()
		start = e.StartPosition()
		if len(o.Invite) > len(players)-1 {
			return nil, "", ErrTooManyGuests
		}
	}
	if o.HostName == "" {
		o.HostName = "You"
	}
	token := newToken()
	guests := o.Invite
	for i := range players {
		switch {
		case players[i].Color == humanColor:
			players[i].Name, players[i].Token, players[i].UserID = o.HostName, token, o.HostUser
		case len(guests) > 0:
			players[i] = store.Player{Name: guests[0].Name, Color: players[i].Color, Open: true, Invited: guests[0].UserID}
			guests = guests[1:]
		}
	}
	if len(o.Invite) > 0 {
		elo = 0 // strength only matters against the AI
	} else if elo >= engine.MaxElo {
		elo = 0 // the top of the scale is just full strength
	} else if elo > 0 {
		elo = max(elo, engine.LowestElo)
	}
	turn, _ := e.SideToMove(start)
	now := time.Now().UTC()
	g := &store.Game{
		ID: bson.NewObjectID().Hex(), Type: o.Type, Elo: elo, Players: players,
		Moves: []store.MoveRecord{}, Position: start, Turn: turn, Status: engine.StatusOngoing,
		CreatedAt: now, UpdatedAt: now,
	}
	g.Thinking = !g.HasOpenSeat() && g.IsAITurn()
	if err := s.store.Create(ctx, g); err != nil {
		return nil, "", err
	}
	if g.Thinking {
		s.startAI(g.ID)
	}
	return g, token, nil
}

// CreateMatched starts a game between two strangers the matchmaker paired,
// giving the colours out at random. Both seats are theirs from the start.
func (s *Service) CreateMatched(ctx context.Context, t engine.GameType, a, b Guest) (*store.Game, error) {
	e, err := s.Engine(t)
	if err != nil {
		return nil, err
	}
	if mrand.Int()%2 == 0 {
		a, b = b, a
	}
	start := e.StartPosition()
	turn, _ := e.SideToMove(start)
	now := time.Now().UTC()
	g := &store.Game{
		ID: bson.NewObjectID().Hex(), Type: t,
		Players: []store.Player{
			{Name: a.Name, Color: engine.White, UserID: a.UserID, Token: newToken()},
			{Name: b.Name, Color: engine.Black, UserID: b.UserID, Token: newToken()},
		},
		Moves: []store.MoveRecord{}, Position: start, Turn: turn, Status: engine.StatusOngoing, CreatedAt: now, UpdatedAt: now,
	}
	return g, s.store.Create(ctx, g)
}

// Accept seats an invited friend on the chair kept for them, and starts play
// once every chair is taken.
func (s *Service) Accept(ctx context.Context, id, userID string) (*store.Game, error) {
	return s.answer(ctx, id, userID, true)
}

// Decline tells the host the invited friend is not coming.
func (s *Service) Decline(ctx context.Context, id, userID string) (*store.Game, error) {
	return s.answer(ctx, id, userID, false)
}

func (s *Service) answer(ctx context.Context, id, userID string, accept bool) (*store.Game, error) {
	unlock := s.lock(id)
	defer unlock()
	g, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	found := false
	for i := range g.Players {
		p := &g.Players[i]
		if !p.Open || p.Invited != userID {
			continue
		}
		found = true
		if accept {
			p.Open, p.Invited, p.UserID, p.Token = false, "", userID, newToken()
		} else {
			p.Open, p.Declined = false, true // nobody else can take a declined chair: the host starts a new game
		}
		break
	}
	if !found {
		return nil, ErrNoOpenSeat
	}
	g.Thinking = !g.HasOpenSeat() && !g.HasDeclined() && g.Status == engine.StatusOngoing && g.IsAITurn()
	g.UpdatedAt = time.Now().UTC()
	if err := s.store.Update(ctx, g); err != nil {
		return nil, err
	}
	s.hub.Publish(g)
	if g.Thinking {
		s.startAI(g.ID)
	}
	return g, nil
}

func (s *Service) Get(ctx context.Context, id string) (*store.Game, error) {
	return s.store.Get(ctx, id)
}

// Seat returns the colour the token or account holds in g, or "" if neither
// holds a seat.
func (s *Service) Seat(g *store.Game, token, userID string) engine.Color {
	for _, p := range g.Players {
		if p.Token != "" && subtle.ConstantTimeCompare([]byte(p.Token), []byte(token)) == 1 || (p.UserID != "" && p.UserID == userID) {
			return p.Color
		}
	}
	return ""
}

// ViewFor returns g as the caller may see it. Games with hidden information
// (dominoes) get their position redacted to the caller's seat; all others come
// back unchanged. Every route that sends a game to a browser goes through it.
func (s *Service) ViewFor(g *store.Game, token, userID string) *store.Game {
	e, err := s.Engine(g.Type)
	if err != nil {
		return g
	}
	p, ok := e.(engine.Private)
	if !ok {
		return g
	}
	v := g.Clone()
	v.Position = p.View(g.Position, s.Seat(g, token, userID))
	return v
}

// LegalMoves lists the moves of the side to move. In a game with hidden
// information that list would reveal a hand, so only the seat to move gets it.
func (s *Service) LegalMoves(ctx context.Context, id, token, userID string) ([]string, error) {
	g, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	e, err := s.Engine(g.Type)
	if err != nil {
		return nil, err
	}
	if _, private := e.(engine.Private); private && s.Seat(g, token, userID) != g.Turn {
		return []string{}, nil
	}
	return e.LegalMoves(g.Position)
}

// Move plays a human move and, if the game goes on, kicks off the AI reply in
// its own goroutine. The HTTP request returns at once; the AI's move reaches
// the browser over the WebSocket.
// token is the seat secret a browser holds; userID the signed-in account (either proves the seat).
func (s *Service) Move(ctx context.Context, id, token, userID, move string) (*store.Game, error) {
	unlock := s.lock(id)
	defer unlock()

	g, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if g.Status != engine.StatusOngoing {
		return nil, ErrGameOver
	}
	if g.HasOpenSeat() || g.HasDeclined() {
		return nil, ErrWaiting
	}
	if g.IsAITurn() {
		return nil, ErrNotYourTurn
	}
	// Only the browser that holds the seat's secret may move for it. Seats
	// without a token (games saved before multiplayer) stay open to anyone.
	for _, p := range g.Players {
		mine := subtle.ConstantTimeCompare([]byte(p.Token), []byte(token)) == 1 || (p.UserID != "" && p.UserID == userID)
		if p.Color == g.Turn && p.Token != "" && !mine {
			return nil, ErrForbidden
		}
	}
	s.cancelAdvice(id) // the position is about to change
	if err := s.apply(g, move, nil); err != nil {
		return nil, err
	}
	g.Thinking = g.Status == engine.StatusOngoing && g.IsAITurn()
	if err := s.store.Update(ctx, g); err != nil {
		return nil, err
	}
	s.hub.Publish(g)
	s.forgetIfOver(g)
	if g.Thinking {
		s.startAI(g.ID)
	}
	return g, nil
}

// forgetIfOver drops the per-game lock and advice of a finished game, so those
// maps do not grow with every game ever played. Any later caller sees the game
// is over from the store and is turned away before it needs the lock again.
func (s *Service) forgetIfOver(g *store.Game) {
	if g.Status == engine.StatusOngoing {
		return
	}
	s.cancelAdvice(g.ID)
	s.advMu.Lock()
	delete(s.adv, g.ID)
	s.advMu.Unlock()
	s.locks.Delete(g.ID)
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
	if g.Status != engine.StatusOngoing || !g.IsAITurn() {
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
	// Some moves (a drawn tile, buying a property) are no considered reply: do not make each wait.
	brisk, _ := e.(engine.Brisk)
	if wait := s.aiDelay - time.Since(start); wait > 0 && (brisk == nil || !brisk.Brisk(res.Move)) {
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
	cur.Thinking = false // set again below if another AI plays next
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
	cur.Thinking = cur.Status == engine.StatusOngoing && cur.IsAITurn() // another AI (or the same one again) is next
	if err := s.store.Update(ctx, cur); err != nil {
		return err
	}
	s.hub.Publish(cur)
	s.forgetIfOver(cur)
	if cur.Thinking {
		s.startAI(cur.ID)
	}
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
	// Options are shown only when one person plays: with friends they would show the opponent's moves.
	if g.Status != engine.StatusOngoing || g.IsAITurn() || g.Humans() != 1 {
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
