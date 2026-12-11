package game

import (
	"context"
	"testing"
	"time"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/checkers"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

func newTestService() *Service {
	return NewService(store.NewMemoryStore(), NewHub(),
		Config{AITimeout: 200 * time.Millisecond, MaxConcurrentAI: 4}, checkers.New(6))
}

// The human (black) moves; the hub should deliver the human's move and then
// the AI's reply, which is computed in a background goroutine.
func TestAIRepliesOverHub(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	g, err := s.Create(ctx, engine.Checkers, engine.Black, "tester", 0)
	if err != nil {
		t.Fatal(err)
	}
	updates, unsub := s.Hub().Subscribe(g.ID)
	defer unsub()
	if _, err := s.Move(ctx, g.ID, "9-13"); err != nil {
		t.Fatal(err)
	}
	for {
		select {
		case msg := <-updates:
			if u, ok := msg.(*store.Game); ok && len(u.Moves) == 2 {
				if u.Turn != engine.Black || u.Thinking {
					t.Fatalf("unexpected state: %+v", u)
				}
				return
			}
		case <-time.After(3 * time.Second):
			t.Fatal("AI never moved")
		}
	}
}

// Many games at once: each runs its own AI goroutines. Run with -race.
func TestManyGamesConcurrently(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	for i := 0; i < 20; i++ {
		if _, err := s.Create(ctx, engine.Checkers, engine.White, "p", 0); err != nil {
			t.Fatal(err)
		}
	}
	s.Wait()
	games, _ := s.List(ctx, 0)
	for _, g := range games {
		if len(g.Moves) != 1 {
			t.Fatalf("game %s has %d moves", g.ID, len(g.Moves))
		}
	}
}

// An engine whose search always runs out of time.
type timeoutEngine struct{ *checkers.Engine }

func (timeoutEngine) BestMove(context.Context, string) (engine.SearchResult, error) {
	return engine.SearchResult{}, context.DeadlineExceeded
}

// A timed-out AI search must not leave the game stuck on the AI's turn.
func TestTimeoutPlaysFallbackMove(t *testing.T) {
	s := NewService(store.NewMemoryStore(), NewHub(),
		Config{AITimeout: time.Second, MaxConcurrentAI: 1}, timeoutEngine{checkers.New(6)})
	ctx := context.Background()
	g, _ := s.Create(ctx, engine.Checkers, engine.White, "p", 0) // AI (black) moves first
	s.Wait()
	got, _ := s.Get(ctx, g.ID)
	if len(got.Moves) != 1 || got.Thinking || got.Turn != engine.White {
		t.Fatalf("game stuck after timeout: %+v", got)
	}
}

// A game saved mid-search (server stopped) gets its AI move after Resume.
func TestResumeRestartsInterruptedSearch(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	e := checkers.New(6)
	pos := e.StartPosition()
	turn, _ := e.SideToMove(pos)
	g := &store.Game{
		ID: "interrupted", Type: engine.Checkers, Position: pos, Turn: turn, Status: engine.StatusOngoing,
		Players:  []store.Player{{Name: "p", Color: turn.Opposite()}, {Name: "AI", Color: turn, IsAI: true}},
		Thinking: true,
	}
	if err := s.store.Create(ctx, g); err != nil {
		t.Fatal(err)
	}
	if err := s.Resume(ctx); err != nil {
		t.Fatal(err)
	}
	s.Wait()
	got, _ := s.Get(ctx, g.ID)
	if len(got.Moves) != 1 || got.Thinking {
		t.Fatalf("AI did not resume: %+v", got)
	}
}

func TestRejectsMoveOutOfTurn(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	g, _ := s.Create(ctx, engine.Checkers, engine.White, "p", 0)
	if _, err := s.Move(ctx, g.ID, "9-13"); err == nil {
		t.Fatal("expected an error while the AI is to move")
	}
	s.Wait()
}

// An engine that reports two scored candidates, worst first, when advising.
type reportingEngine struct{ *checkers.Engine }

func (r reportingEngine) Advise(ctx context.Context, pos string) error {
	moves, _ := r.LegalMoves(pos)
	engine.ReportProgress(ctx, engine.Candidate{Move: moves[0], Score: 10})
	engine.ReportProgress(ctx, engine.Candidate{Move: moves[1], Score: 50})
	return nil
}

// The thinking shelf shows the HUMAN's options: scored while it is their
// turn, streamed best first, replayed to a client that connects late.
func TestAdviceIsStreamedForTheHuman(t *testing.T) {
	s := NewService(store.NewMemoryStore(), NewHub(),
		Config{AITimeout: time.Second, MaxConcurrentAI: 1}, reportingEngine{checkers.New(6)})
	ctx := context.Background()
	g, _ := s.Create(ctx, engine.Checkers, engine.Black, "p", 0) // black moves first: the human
	updates, unsub := s.Hub().Subscribe(g.ID)
	defer unsub()
	s.EnsureAdvice(g)
	s.EnsureAdvice(g) // a second call for the same position must not start a second search
	for {
		select {
		case msg := <-updates:
			if th, ok := msg.(Thinking); ok && len(th.Candidates) == 2 {
				if th.Candidates[0].Score != 50 || th.Total < 2 {
					t.Fatalf("shortlist not sorted best first: %+v", th)
				}
				if late, ok := s.LatestThinking(g); !ok || len(late.Candidates) != 2 {
					t.Fatalf("late client gets nothing: %+v", late)
				}
				return
			}
		case <-time.After(3 * time.Second):
			t.Fatal("no thinking message")
		}
	}
}

// The AI waits out its delay: the reply never lands sooner than aiDelay.
func TestAIWaitsForItsDelay(t *testing.T) {
	s := NewService(store.NewMemoryStore(), NewHub(),
		Config{AITimeout: time.Second, AIDelay: 400 * time.Millisecond, MaxConcurrentAI: 1}, checkers.New(4))
	ctx := context.Background()
	start := time.Now()
	s.Create(ctx, engine.Checkers, engine.White, "p", 0) // AI (black) moves first
	s.Wait()
	if d := time.Since(start); d < 400*time.Millisecond {
		t.Fatalf("AI answered after %s, before its delay", d)
	}
}

// An engine that remembers the strength it was asked to play at.
type eloEngine struct {
	*checkers.Engine
	got chan int
}

func (e eloEngine) BestMove(ctx context.Context, pos string) (engine.SearchResult, error) {
	e.got <- engine.EloFrom(ctx)
	return e.Engine.BestMove(ctx, pos)
}

// The Elo chosen when the game is made reaches the engine, and the top of the
// scale means full strength.
func TestEloReachesTheEngine(t *testing.T) {
	got := make(chan int, 2)
	s := NewService(store.NewMemoryStore(), NewHub(),
		Config{AITimeout: time.Second, MaxConcurrentAI: 1}, eloEngine{checkers.New(4), got})
	ctx := context.Background()
	s.Create(ctx, engine.Checkers, engine.White, "p", 1500) // AI moves first
	s.Create(ctx, engine.Checkers, engine.White, "p", engine.MaxElo)
	s.Wait()
	a, b := <-got, <-got
	if !(a == 1500 && b == 0 || a == 0 && b == 1500) {
		t.Fatalf("engine saw Elo %d and %d, want 1500 and 0", a, b)
	}
}
