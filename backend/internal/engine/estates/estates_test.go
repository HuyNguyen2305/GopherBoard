package estates

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

func game(n int) *State { return newState(seatOrder[:n], 0, 1) }

// rig sets the generator so the next roll is d1 and d2.
func rig(t *testing.T, s *State, d1, d2 int) {
	t.Helper()
	for seed := uint64(0); seed < 1<<20; seed++ {
		g := State{Rng: seed}
		if g.die() == d1 && g.die() == d2 {
			s.Rng = seed
			return
		}
	}
	t.Fatalf("no seed rolls %d and %d", d1, d2)
}

func do(t *testing.T, s *State, moves ...string) {
	t.Helper()
	for _, m := range moves {
		if err := s.apply(m); err != nil {
			t.Fatalf("%s: %v (legal: %v)", m, err, s.legal())
		}
	}
}

func own(s *State, p int, squares ...int) {
	for _, sq := range squares {
		s.Owner[sq] = p
	}
}

func TestBoardIsComplete(t *testing.T) {
	counts := map[Kind]int{}
	for _, sq := range Board {
		counts[sq.Kind]++
	}
	if counts[KProp] != 22 || counts[KRail] != 4 || counts[KUtil] != 2 || counts[KTax] != 2 || counts[KFortune] != 6 {
		t.Fatalf("kinds: %v", counts)
	}
	want := [groups]int{2, 3, 3, 3, 3, 3, 3, 2}
	for g, sqs := range group {
		if len(sqs) != want[g] {
			t.Errorf("group %d has %d streets, want %d", g, len(sqs), want[g])
		}
		for _, sq := range sqs {
			r := Board[sq].Rent
			if !slices.IsSorted(r[:]) || Board[sq].House == 0 {
				t.Errorf("%s: rents %v, house %d", Board[sq].Name, r, Board[sq].House)
			}
		}
	}
}

func TestMovingBuyingAndPassingGo(t *testing.T) {
	s := game(2)
	rig(t, s, 1, 2) // 3: Slice Street
	do(t, s, "roll")
	if s.Pos[0] != 3 || s.Phase != phaseLand || !slices.Equal(s.legal(), []string{"buy", "pass"}) {
		t.Fatalf("landing: pos %d phase %s legal %v", s.Pos[0], s.Phase, s.legal())
	}
	do(t, s, "buy")
	if s.Owner[3] != 0 || s.Cash[0] != startCash-60 || s.Turn != 1 || s.Phase != phaseRoll {
		t.Fatalf("after buying: owner %d cash %d turn %d phase %s", s.Owner[3], s.Cash[0], s.Turn, s.Phase)
	}

	s = game(2)
	s.Pos[0] = 38
	rig(t, s, 1, 4) // 5 steps: past Go to square 3
	do(t, s, "roll", "pass")
	if s.Cash[0] != startCash+goPay || s.Owner[3] != -1 {
		t.Fatalf("passing Go: cash %d", s.Cash[0])
	}

	s = game(2)
	s.Pos[0] = 36
	rig(t, s, 1, 3) // exactly onto Go
	do(t, s, "roll")
	if s.Pos[0] != 0 || s.Cash[0] != startCash+goPay {
		t.Fatalf("landing on Go: pos %d cash %d", s.Pos[0], s.Cash[0])
	}
}

func TestRent(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(s *State)
		from   int // where the roller starts
		d1, d2 int
		rent   int // the roller lands on from+d1+d2
	}{
		{"a lone street", func(s *State) { own(s, 1, 3) }, 0, 1, 2, 4},
		{"a full colour set doubles bare streets", func(s *State) { own(s, 1, 1, 3) }, 0, 1, 2, 8},
		{"houses count instead", func(s *State) { own(s, 1, 1, 3); s.Houses[3] = 2 }, 0, 1, 2, 60},
		{"a hotel", func(s *State) { own(s, 1, 1, 3); s.Houses[3] = 5 }, 0, 1, 2, 450},
		{"a mortgaged street pays nothing", func(s *State) { own(s, 1, 3); s.Mort[3] = true }, 0, 1, 2, 0},
		{"one railroad", func(s *State) { own(s, 1, 5) }, 0, 2, 3, 25},
		{"three railroads", func(s *State) { own(s, 1, 5, 15, 25) }, 0, 2, 3, 100},
		{"one utility is 4 times the dice", func(s *State) { own(s, 1, 12) }, 3, 4, 5, 4 * 9},
		{"both utilities are 10 times", func(s *State) { own(s, 1, 12, 28) }, 3, 4, 5, 10 * 9},
	}
	for _, c := range cases {
		s := game(2)
		c.setup(s)
		s.Pos[0] = c.from
		rig(t, s, c.d1, c.d2)
		do(t, s, "roll")
		if got := startCash - s.Cash[0]; got != c.rent || s.Cash[1] != startCash+c.rent {
			t.Errorf("%s: paid %d, owner got %d, want %d", c.name, got, s.Cash[1]-startCash, c.rent)
		}
	}
}

func TestTaxAndGoToJail(t *testing.T) {
	s := game(2)
	rig(t, s, 1, 3) // square 4: income tax
	do(t, s, "roll")
	if s.Cash[0] != startCash-200 {
		t.Fatalf("income tax: cash %d", s.Cash[0])
	}
	s = game(2)
	s.Pos[0] = 26
	rig(t, s, 1, 3) // square 30: go to jail
	do(t, s, "roll")
	if s.Pos[0] != jailSquare || s.Jail[0] != 1 || s.Turn != 1 {
		t.Fatalf("go to jail: pos %d jail %d turn %d", s.Pos[0], s.Jail[0], s.Turn)
	}
}

func TestDoublesRollAgain(t *testing.T) {
	s := game(2)
	rig(t, s, 2, 2)
	do(t, s, "roll") // square 4 is tax, so nothing to decide: the doubles roll comes straight back
	if s.Turn != 0 || s.Phase != phaseRoll || s.Doubles != 1 {
		t.Fatalf("after doubles: turn %d phase %s doubles %d", s.Turn, s.Phase, s.Doubles)
	}
}

func TestThreeDoublesGoToJail(t *testing.T) {
	s := game(2)
	s.Doubles = 2
	rig(t, s, 3, 3)
	do(t, s, "roll")
	if s.Jail[0] != 1 || s.Pos[0] != jailSquare || s.Turn != 1 || s.Doubles != 0 {
		t.Fatalf("third double: jail %d pos %d turn %d", s.Jail[0], s.Pos[0], s.Turn)
	}
}

func TestJail(t *testing.T) {
	// pay the fine, then roll normally
	s := game(2)
	s.Pos[0], s.Jail[0] = jailSquare, 1
	do(t, s, "jail-pay")
	if s.Jail[0] != 0 || s.Cash[0] != startCash-jailFine || s.Phase != phaseRoll || s.Turn != 0 {
		t.Fatalf("paid: jail %d cash %d", s.Jail[0], s.Cash[0])
	}
	// doubles free you and move you, with no second roll
	s = game(2)
	s.Pos[0], s.Jail[0] = jailSquare, 1
	rig(t, s, 2, 2)
	do(t, s, "roll")
	if s.Jail[0] != 0 || s.Pos[0] != 14 || s.Doubles != 0 {
		t.Fatalf("doubles out: jail %d pos %d doubles %d", s.Jail[0], s.Pos[0], s.Doubles)
	}
	// a failed try keeps you in and passes the turn; the third pays and moves
	s = game(2)
	s.Pos[0], s.Jail[0] = jailSquare, 1
	rig(t, s, 1, 2)
	do(t, s, "roll")
	if s.Jail[0] != 2 || s.Pos[0] != jailSquare || s.Turn != 1 {
		t.Fatalf("first miss: jail %d pos %d turn %d", s.Jail[0], s.Pos[0], s.Turn)
	}
	s.Turn, s.Jail[0] = 0, 3
	rig(t, s, 1, 2)
	do(t, s, "roll")
	if s.Jail[0] != 0 || s.Cash[0] != startCash-jailFine || s.Pos[0] != 13 {
		t.Fatalf("third miss: jail %d cash %d pos %d", s.Jail[0], s.Cash[0], s.Pos[0])
	}
	// the fine is only on offer when you can pay it
	s = game(2)
	s.Pos[0], s.Jail[0], s.Cash[0] = jailSquare, 1, 10
	if slices.Contains(s.legal(), "jail-pay") {
		t.Fatal("jail-pay offered without the cash")
	}
}

func TestBuildingSellingAndMortgages(t *testing.T) {
	s := game(2)
	own(s, 0, 1) // half a set
	if slices.Contains(s.legal(), "build:1") {
		t.Fatal("built on half a set")
	}
	own(s, 0, 3)
	do(t, s, "build:1")
	if s.Houses[1] != 1 || s.Cash[0] != startCash-50 {
		t.Fatalf("built: houses %d cash %d", s.Houses[1], s.Cash[0])
	}
	if slices.Contains(s.legal(), "build:1") || !slices.Contains(s.legal(), "build:3") {
		t.Fatalf("building must be even: %v", s.legal())
	}
	if slices.Contains(s.legal(), "mortgage:3") || slices.Contains(s.legal(), "mortgage:1") {
		t.Fatalf("mortgaging a colour set with houses: %v", s.legal())
	}
	do(t, s, "build:3", "build:1", "build:3", "build:1", "build:3", "build:1", "build:3", "build:1")
	if s.Houses[1] != 5 || s.Houses[3] != 4 {
		t.Fatalf("to a hotel: %d and %d", s.Houses[1], s.Houses[3])
	}
	do(t, s, "build:3")
	if slices.Contains(s.legal(), "build:1") {
		t.Fatal("a sixth building")
	}
	cash := s.Cash[0]
	do(t, s, "sell:1")
	if s.Houses[1] != 4 || s.Cash[0] != cash+25 || slices.Contains(s.legal(), "sell:3") == false && s.Houses[3] == 5 {
		t.Fatalf("sold: houses %d cash %d", s.Houses[1], s.Cash[0])
	}
	// mortgage and lift it again: 60 pays 30 and costs 33 to lift
	s = game(2)
	own(s, 0, 1)
	do(t, s, "mortgage:1")
	if !s.Mort[1] || s.Cash[0] != startCash+30 {
		t.Fatalf("mortgage: %v cash %d", s.Mort[1], s.Cash[0])
	}
	do(t, s, "unmortgage:1")
	if s.Mort[1] || s.Cash[0] != startCash-3 {
		t.Fatalf("lifting: %v cash %d", s.Mort[1], s.Cash[0])
	}
	// a mortgaged street blocks building on its colour
	s = game(2)
	own(s, 0, 1, 3)
	s.Mort[1] = true
	if slices.Contains(s.legal(), "build:3") {
		t.Fatal("built beside a mortgaged street")
	}
}

func TestDebtsAreRaisedThenBankruptcy(t *testing.T) {
	// 10 in cash and the 60 street: the rent of 25 is raised by mortgaging it
	s := game(2)
	s.Cash[0] = 10
	own(s, 0, 3)
	own(s, 1, 5)
	s.Pos[0] = 2
	rig(t, s, 1, 2)
	do(t, s, "roll")
	if s.Out[0] || s.Cash[0] != 15 || !s.Mort[3] || s.Cash[1] != startCash+25 {
		t.Fatalf("raised: out %v cash %d mortgaged %v", s.Out[0], s.Cash[0], s.Mort[3])
	}
	// nothing to sell: bankrupt to the player owed. Their mortgaged street goes too.
	s = game(2)
	s.Cash[0] = 20
	own(s, 0, 3)
	s.Mort[3] = true
	own(s, 1, 5)
	s.Pos[0] = 2
	rig(t, s, 1, 2)
	do(t, s, "roll")
	if !s.Out[0] || s.Owner[3] != 1 || !s.Mort[3] || s.Cash[1] != startCash+20 {
		t.Fatalf("bankrupt: out %v owner %d cash %d", s.Out[0], s.Owner[3], s.Cash[1])
	}
	if st, _ := New().Status(s.String()); st != "blue_won" {
		t.Fatalf("status %s", st)
	}
	// bankrupt to the bank: the properties go back, unmortgaged
	s = game(2)
	s.Cash[0] = 5
	own(s, 0, 3)
	s.Mort[3] = true
	s.Pos[0] = 0
	rig(t, s, 1, 3) // income tax
	do(t, s, "roll")
	if !s.Out[0] || s.Owner[3] != -1 || s.Mort[3] {
		t.Fatalf("to the bank: out %v owner %d mortgaged %v", s.Out[0], s.Owner[3], s.Mort[3])
	}
}

func TestRoundLimitGoesToTheRichest(t *testing.T) {
	s := game(2)
	s.Round, s.Turn = maxRounds, 1
	s.endTurn() // the last seat finishes: round 101 begins and the game is over
	if st, _ := New().Status(s.String()); s.Round != maxRounds+1 || st == engine.StatusOngoing {
		t.Fatalf("round %d status %s", s.Round, st)
	}
	s = game(2)
	s.Round = maxRounds + 1
	own(s, 0, 39)
	if st, _ := New().Status(s.String()); st != "red_won" {
		t.Fatalf("richest at the limit: %s", st)
	}
	s.Cash[1] += 400
	if st, _ := New().Status(s.String()); st != engine.StatusDraw {
		t.Fatalf("equal net worth: %s", st)
	}
}

func TestIllegalMovesAreRefused(t *testing.T) {
	e := New()
	pos := e.StartPositionFor(seatOrder[:2])
	for _, bad := range []string{"buy", "end", "build:1", "mortgage:3", "unmortgage:1", "jail-pay", "x", "", "roll:1"} {
		if _, err := e.Apply(pos, bad); !errors.Is(err, engine.ErrIllegalMove) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if _, err := e.LegalMoves("{}"); err == nil {
		t.Error("an empty position was accepted")
	}
}

func TestSeatsAndView(t *testing.T) {
	got, err := New().Seats(engine.Yellow, 2)
	if err != nil || !slices.Equal(got, []engine.Color{engine.Yellow, engine.Green, engine.Red}) {
		t.Fatalf("seats %v %v", got, err)
	}
	if _, err := New().Seats(engine.White, 1); err == nil {
		t.Fatal("white is not an estates colour")
	}
	pos := New().StartPosition()
	view := New().View(pos, engine.Red)
	if !strings.Contains(view, `"rng":0`) || strings.Contains(pos, `"rng":0`) {
		t.Fatalf("the generator must be hidden: %s", view)
	}
	var a, b State
	a2, _ := parse(pos)
	b2, _ := parse(view)
	a, b = *a2, *b2
	a.Rng, b.Rng, a.Deck, b.Deck = 0, 0, nil, nil
	if a.String() != b.String() {
		t.Fatal("the view changed more than the generator")
	}
}

// Whole games between AIs, checked move by move in one pass (playing them is the slow part): the game
// always ends, nothing impossible appears, replaying the moves gives the same game, replaying a move's events
// on the old position gives the new one, and every seat's books balance.
func TestAIGames(t *testing.T) {
	e := New()
	auctions, sold := 0, 0 // the games must really include auctions, or checking them proves nothing
	for g := 0; g < 30; g++ {
		start := e.StartPositionFor(seatOrder[:2+g%3])
		pos, moves := start, []string{}
		for n := 0; ; n++ {
			if st, _ := e.Status(pos); st != engine.StatusOngoing {
				break
			}
			if n > 20000 {
				t.Fatalf("game %d did not end", g)
			}
			res, err := e.BestMove(context.Background(), pos)
			if err != nil {
				t.Fatal(err)
			}
			prev, _ := parse(pos)
			if pos, err = e.Apply(pos, res.Move); err != nil {
				t.Fatalf("AI played %s: %v", res.Move, err)
			}
			moves = append(moves, res.Move)
			checkRules(t, pos)
			next, _ := parse(pos)

			evs := newEvents(next, prev.Seq)
			for _, ev := range evs {
				auctions += btoi(ev.Kind == "auction")
				sold += btoi(ev.Kind == "buy" && ev.Why == "auction")
			}
			if len(evs) > 0 && (evs[0].Seq != prev.Seq+1 || evs[len(evs)-1].Seq != next.Seq) || len(evs) == 0 && next.Seq != prev.Seq { // "pass" can change nothing
				t.Fatalf("game %d move %s: events do not run on from seq %d: %+v", g, res.Move, prev.Seq, evs)
			}
			if got := replay(*prev, evs); !sameTable(got, *next) {
				t.Fatalf("game %d move %s: replay differs\nevents %+v\nreplay %+v\nserver %+v", g, res.Move, evs, got, *next)
			}
			for p := range next.Seats {
				if got := startCash + total(next.Flow[p].In) - total(next.Flow[p].Out); got != next.Cash[p] {
					t.Fatalf("game %d seat %d: cash %d but the books say %d (%+v)", g, p, next.Cash[p], got, next.Flow[p])
				}
			}
		}
		replayed := start
		for _, m := range moves {
			replayed, _ = e.Apply(replayed, m)
		}
		if replayed != pos {
			t.Fatalf("game %d: replaying the moves gave a different position", g)
		}
	}
	if auctions == 0 || sold == 0 {
		t.Fatalf("AI games held %d auctions and sold %d properties at auction", auctions, sold)
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func checkRules(t *testing.T, pos string) {
	t.Helper()
	s, err := parse(pos)
	if err != nil {
		t.Fatal(err)
	}
	for p := range s.Seats {
		if s.Cash[p] < 0 {
			t.Fatalf("seat %d has %d: %s", p, s.Cash[p], pos)
		}
		if s.Jail[p] > 0 && s.Pos[p] != jailSquare {
			t.Fatalf("seat %d is in jail away from the jail square: %s", p, pos)
		}
	}
	for sq, o := range s.Owner {
		if o >= 0 && s.Out[o] {
			t.Fatalf("square %d belongs to a bankrupt player: %s", sq, pos)
		}
		if s.Houses[sq] > 0 && (Board[sq].Kind != KProp || !s.ownsGroup(o, Board[sq].Group) || s.Mort[sq]) {
			t.Fatalf("houses on square %d that cannot hold them: %s", sq, pos)
		}
	}
	for g := range group {
		if lo, hi := s.houseRange(g); hi-lo > 1 {
			t.Fatalf("uneven building in group %d: %s", g, pos)
		}
	}
}
