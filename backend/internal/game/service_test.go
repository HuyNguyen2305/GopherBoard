package game

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/checkers"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/parcheesi"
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
	g, tok, err := s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.Black, HostName: "tester"})
	if err != nil {
		t.Fatal(err)
	}
	updates, unsub := s.Hub().Subscribe(g.ID)
	defer unsub()
	if _, err := s.Move(ctx, g.ID, tok, "", "9-13"); err != nil {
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
		if _, _, err := s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.White, HostName: "p"}); err != nil {
			t.Fatal(err)
		}
	}
	s.Wait()
	games, _ := s.store.List(ctx, 0)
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
	g, _, _ := s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.White, HostName: "p"}) // AI (black) moves first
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
	g, tok, _ := s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.White, HostName: "p"})
	if _, err := s.Move(ctx, g.ID, tok, "", "9-13"); err == nil {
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
	g, _, _ := s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.Black, HostName: "p"}) // black moves first: the human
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
	_, _, _ = s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.White, HostName: "p"}) // AI (black) moves first
	s.Wait()
	if d := time.Since(start); d < 400*time.Millisecond {
		t.Fatalf("AI answered after %s, before its delay", d)
	}
}

// An engine whose AI moves need no thinking pause (a drawn tile, buying a property): they skip the delay.
type briskEngine struct{ *checkers.Engine }

func (briskEngine) Brisk(string) bool { return true }

func TestBriskAIMovesSkipTheDelay(t *testing.T) {
	s := NewService(store.NewMemoryStore(), NewHub(),
		Config{AITimeout: time.Second, AIDelay: 600 * time.Millisecond, MaxConcurrentAI: 1}, briskEngine{checkers.New(4)})
	start := time.Now()
	_, _, _ = s.Create(context.Background(), CreateOpts{Type: engine.Checkers, Color: engine.White, HostName: "p"}) // AI (black) moves first
	s.Wait()
	if d := time.Since(start); d > 400*time.Millisecond {
		t.Fatalf("a brisk AI move waited %s for the delay", d)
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
	_, _, _ = s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.White, HostName: "p", Elo: 1500}) // AI moves first
	_, _, _ = s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.White, HostName: "p", Elo: engine.MaxElo})
	s.Wait()
	a, b := <-got, <-got
	if !(a == 1500 && b == 0 || a == 0 && b == 1500) {
		t.Fatalf("engine saw Elo %d and %d, want 1500 and 0", a, b)
	}
}

// With three AIs seated, the AIs play on in turn until it is the human's turn.
func TestParcheesiAIsChainUntilTheHumansTurn(t *testing.T) {
	s := NewService(store.NewMemoryStore(), NewHub(), Config{AITimeout: time.Second, MaxConcurrentAI: 4}, parcheesi.New())
	ctx := context.Background()
	g, _, err := s.Create(ctx, CreateOpts{Type: engine.Parcheesi, Color: engine.Blue, HostName: "tester", Opponents: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Players) != 4 {
		t.Fatalf("players: %+v", g.Players)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		cur, _ := s.Get(ctx, g.ID)
		if cur.Turn == engine.Blue && !cur.Thinking {
			return // red went first (an AI), and play came round to the human
		}
		if time.Now().After(deadline) {
			t.Fatalf("play never reached the human: %+v", cur)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Two people and one AI at a Parcheesi table: the AI waits for the table to fill.
func TestParcheesiMixedSeats(t *testing.T) {
	s := NewService(store.NewMemoryStore(), NewHub(), Config{AITimeout: time.Second, MaxConcurrentAI: 2}, parcheesi.New())
	ctx := context.Background()
	g, _, err := s.Create(ctx, CreateOpts{Type: engine.Parcheesi, Color: engine.Red, HostName: "Huy", Opponents: 1, Invite: []Guest{{UserID: "u2", Name: "mai"}}})
	if err != nil {
		t.Fatal(err)
	}
	open, ais := 0, 0
	for _, p := range g.Players {
		if p.Open {
			open++
		}
		if p.IsAI {
			ais++
		}
	}
	if len(g.Players) != 3 || open != 1 || ais != 1 || g.Thinking {
		t.Fatalf("seats: %+v thinking %v", g.Players, g.Thinking)
	}
}

// Invited friends hold a chair the game waits for; only the invitee can take it,
// and the signed-in user (not just the seat secret) may play the seat.
func TestInvitedFriendAcceptsAndPlays(t *testing.T) {
	s := NewService(store.NewMemoryStore(), NewHub(), Config{AITimeout: time.Second, MaxConcurrentAI: 2}, checkers.New(6))
	ctx := context.Background()
	g, hostTok, err := s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.Black, HostName: "huy", HostUser: "u1", Invite: []Guest{{UserID: "u2", Name: "mai"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !g.HasOpenSeat() || g.Thinking {
		t.Fatalf("should be waiting: %+v", g.Players)
	}
	if _, err := s.Move(ctx, g.ID, hostTok, "u1", "9-13"); !errors.Is(err, ErrWaiting) {
		t.Fatalf("moving before the friend accepts: %v", err)
	}
	if _, err := s.Accept(ctx, g.ID, "stranger"); !errors.Is(err, ErrNoOpenSeat) {
		t.Fatalf("a stranger took the chair: %v", err)
	}
	updates, unsub := s.Hub().Subscribe(g.ID)
	defer unsub()
	if g, err = s.Accept(ctx, g.ID, "u2"); err != nil || g.HasOpenSeat() {
		t.Fatalf("accept: %v %+v", err, g.Players)
	}
	if u, ok := (<-updates).(*store.Game); !ok || u.HasOpenSeat() {
		t.Fatal("the acceptance was not published")
	}
	if b, _ := json.Marshal(g); bytes.Contains(b, []byte(hostTok)) {
		t.Fatal("a seat secret leaked into the game JSON")
	}
	if _, err := s.Move(ctx, g.ID, "", "u2", "9-13"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("white moving for black: %v", err)
	}
	if _, err := s.Move(ctx, g.ID, "", "u1", "9-13"); err != nil { // signed in as the host, no seat secret
		t.Fatalf("the host's move by account: %v", err)
	}
}

func TestDeclinedInvitationKeepsTheGameFromStarting(t *testing.T) {
	s := NewService(store.NewMemoryStore(), NewHub(), Config{AITimeout: time.Second, MaxConcurrentAI: 2}, checkers.New(6))
	ctx := context.Background()
	g, tok, _ := s.Create(ctx, CreateOpts{Type: engine.Checkers, Color: engine.Black, HostName: "huy", HostUser: "u1", Invite: []Guest{{UserID: "u2", Name: "mai"}}})
	if g, _ = s.Decline(ctx, g.ID, "u2"); !g.HasDeclined() {
		t.Fatal("not marked declined")
	}
	if _, err := s.Move(ctx, g.ID, tok, "u1", "9-13"); !errors.Is(err, ErrWaiting) {
		t.Fatalf("a game whose friend declined must not start: %v", err)
	}
}

func TestMatchedStrangersBothHoldTheirSeats(t *testing.T) {
	s := NewService(store.NewMemoryStore(), NewHub(), Config{AITimeout: time.Second, MaxConcurrentAI: 2}, checkers.New(6))
	g, err := s.CreateMatched(context.Background(), engine.Checkers, Guest{UserID: "u1", Name: "huy"}, Guest{UserID: "u2", Name: "mai"})
	if err != nil || g.HasOpenSeat() || g.Humans() != 2 {
		t.Fatalf("%v %+v", err, g.Players)
	}
	mover := g.Players[0].UserID
	if g.Turn == g.Players[1].Color {
		mover = g.Players[1].UserID
	}
	if _, err := s.Move(context.Background(), g.ID, "", "u-other", "9-13"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("an outsider moved: %v", err)
	}
	if _, err := s.Move(context.Background(), g.ID, "", mover, "9-13"); err != nil && !errors.Is(err, engine.ErrIllegalMove) {
		t.Fatalf("the player to move was refused: %v", err)
	}
}

func TestTooManyInvitesForATwoSeatGame(t *testing.T) {
	s := newTestService()
	_, _, err := s.Create(context.Background(), CreateOpts{Type: engine.Checkers, Color: engine.White, HostName: "h",
		Invite: []Guest{{UserID: "a", Name: "a"}, {UserID: "b", Name: "b"}}})
	if !errors.Is(err, ErrTooManyGuests) {
		t.Fatalf("want ErrTooManyGuests, got %v", err)
	}
}

func TestFinishedGameLeavesNoLockBehind(t *testing.T) {
	s := newTestService()
	g := &store.Game{ID: "done", Status: engine.StatusOngoing}
	s.locks.Store(g.ID, &sync.Mutex{})
	g.Status = "white_won"
	s.forgetIfOver(g)
	if _, ok := s.locks.Load(g.ID); ok {
		t.Fatal("lock kept for a finished game")
	}
}
