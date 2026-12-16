package estates

import (
	"encoding/json"
	"slices"
	"testing"
)

// Card numbers, so the tests read like the deck. They must match the order of `cards`.
const (
	cBankError = 0
	cFine50    = 5
	cJailFree  = 7
	cToGo      = 8
	cToGardens = 9
	cToStation = 10
	cBack3     = 11
	cJail      = 12
	cBirthday  = 13
	cDinner    = 14
	cRepairs   = 15
)

// draws puts player 0 on the Fortune square 7 by rolling 3+4, with card c on top of the deck.
func draws(t *testing.T, s *State, c int) {
	t.Helper()
	s.Deck[s.Drawn%deckSize] = c
	rig(t, s, 3, 4)
	do(t, s, "roll")
}

func cardEvents(s *State) (n int) {
	for _, e := range s.Log {
		if e.Kind == "card" {
			n++
		}
	}
	return
}

func TestDeckHasSixteenDistinctCards(t *testing.T) {
	if len(cards) != deckSize {
		t.Fatalf("%d cards", len(cards))
	}
	d := slices.Clone(game(2).Deck)
	slices.Sort(d)
	for i, c := range d {
		if i != c || len(d) != deckSize {
			t.Fatalf("deck %v", d)
		}
	}
	if slices.Equal(game(2).Deck, newState(seatOrder[:2], 0, 99).Deck) {
		t.Fatal("different seeds should shuffle differently")
	}
}

func TestFortuneSquareDrawsAndRecordsTheCard(t *testing.T) {
	s := game(2)
	draws(t, s, cBankError)
	if s.Drawn != 1 || cardEvents(s) != 1 || s.Cash[0] != 1550 {
		t.Fatalf("drawn %d, card events %d, cash %d", s.Drawn, cardEvents(s), s.Cash[0])
	}
	for _, e := range s.Log {
		if e.Kind == "card" && (e.P != 0 || e.Why != cards[cBankError].Text) {
			t.Fatalf("card event %+v", e)
		}
	}
}

func TestCardEffects(t *testing.T) {
	cases := []struct {
		name  string
		card  int
		setup func(*State)
		check func(*testing.T, *State)
	}{
		{"fine", cFine50, nil, func(t *testing.T, s *State) {
			if s.Cash[0] != 1450 {
				t.Fatalf("cash %d", s.Cash[0])
			}
		}},
		{"to Go", cToGo, nil, func(t *testing.T, s *State) {
			if s.Pos[0] != 0 || s.Cash[0] != 1700 {
				t.Fatalf("pos %d cash %d", s.Pos[0], s.Cash[0])
			}
		}},
		{"forward without passing Go, then the square is offered", cToGardens, nil, func(t *testing.T, s *State) {
			if s.Pos[0] != 11 || s.Cash[0] != 1500 || s.Phase != phaseLand {
				t.Fatalf("pos %d cash %d phase %s", s.Pos[0], s.Cash[0], s.Phase)
			}
		}},
		{"forward past Go", cToStation, nil, func(t *testing.T, s *State) {
			if s.Pos[0] != 5 || s.Cash[0] != 1700 || s.Phase != phaseLand {
				t.Fatalf("pos %d cash %d phase %s", s.Pos[0], s.Cash[0], s.Phase)
			}
		}},
		{"back three lands on the tax square", cBack3, nil, func(t *testing.T, s *State) {
			if s.Pos[0] != 4 || s.Cash[0] != 1300 || s.Turn != 1 {
				t.Fatalf("pos %d cash %d turn %d", s.Pos[0], s.Cash[0], s.Turn)
			}
		}},
		{"jail", cJail, nil, func(t *testing.T, s *State) {
			if s.Pos[0] != jailSquare || s.Jail[0] != 1 || s.Turn != 1 {
				t.Fatalf("pos %d jail %d turn %d", s.Pos[0], s.Jail[0], s.Turn)
			}
		}},
		{"everyone pays you", cBirthday, nil, func(t *testing.T, s *State) {
			if s.Cash[0] != 1550 || s.Cash[1] != 1475 || s.Cash[2] != 1475 {
				t.Fatalf("cash %v", s.Cash)
			}
		}},
		{"you pay everyone", cDinner, nil, func(t *testing.T, s *State) {
			if s.Cash[0] != 1450 || s.Cash[1] != 1525 || s.Cash[2] != 1525 {
				t.Fatalf("cash %v", s.Cash)
			}
		}},
		{"repairs", cRepairs, func(s *State) { own(s, 0, 1, 3); s.Houses[1], s.Houses[3] = 4, 5 }, func(t *testing.T, s *State) {
			if s.Cash[0] != 1500-(4*25+100) {
				t.Fatalf("cash %d", s.Cash[0])
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := game(3)
			if c.setup != nil {
				c.setup(s)
			}
			draws(t, s, c.card)
			c.check(t, s)
			checkRules(t, s.String())
		})
	}
}

func TestBackThreeCanLandOnAnotherFortune(t *testing.T) {
	s := game(2)
	s.Pos[0] = 30
	s.Deck[0], s.Deck[1] = cBack3, cBankError
	rig(t, s, 2, 4) // 30 + 6 = 36
	do(t, s, "roll")
	if s.Drawn != 2 || s.Pos[0] != 33 || s.Cash[0] != 1550 {
		t.Fatalf("drawn %d pos %d cash %d", s.Drawn, s.Pos[0], s.Cash[0])
	}
}

func TestCardBankruptcy(t *testing.T) {
	s := game(3)
	s.Cash[0] = 10
	draws(t, s, cDinner)
	if !s.Out[0] || s.Cash[1] != 1510 || s.Cash[2] != 1500 || s.Turn == 0 {
		t.Fatalf("out %v cash %v turn %d", s.Out, s.Cash, s.Turn)
	}
	if last := s.Log[len(s.Log)-2]; last.Kind != "bankrupt" || last.P != 0 || last.To != 1 {
		t.Fatalf("log tail %+v", s.Log[len(s.Log)-3:])
	}
	checkRules(t, s.String())
}

func TestViewHidesTheDeck(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal([]byte(New().View(New().StartPosition(), "red")), &m); err != nil {
		t.Fatal(err)
	}
	if m["deck"] != nil || m["rng"] != float64(0) {
		t.Fatalf("view leaks: deck %v rng %v", m["deck"], m["rng"])
	}
}

func TestOldPositionGetsADeck(t *testing.T) {
	var m map[string]any
	_ = json.Unmarshal([]byte(New().StartPosition()), &m)
	delete(m, "deck")
	delete(m, "drawn")
	b, _ := json.Marshal(m)
	s, err := parse(string(b))
	if err != nil || len(s.Deck) != deckSize {
		t.Fatalf("%v deck %v", err, s.Deck)
	}
	s2, _ := parse(string(b))
	if !slices.Equal(s.Deck, s2.Deck) {
		t.Fatal("the same stored position must give the same deck")
	}
}

func inJail(s *State, p int) {
	s.Pos[p], s.Jail[p], s.Turn, s.Phase = jailSquare, 1, p, phaseRoll
}

func TestJailFreeCardIsKeptAndUsed(t *testing.T) {
	s := game(2)
	draws(t, s, cJailFree)
	if s.JailCards[0] != 1 || s.Cash[0] != startCash {
		t.Fatalf("kept %d, cash %d", s.JailCards[0], s.Cash[0])
	}
	inJail(s, 0)
	if !slices.Contains(s.legal(), "jail-card") {
		t.Fatalf("the card should be playable in jail: %v", s.legal())
	}
	do(t, s, "jail-card")
	last := s.Log[len(s.Log)-1]
	if s.Jail[0] != 0 || s.JailCards[0] != 0 || s.Cash[0] != startCash || last.Kind != "free" || last.Why != "card" {
		t.Fatalf("jail %d, cards %d, cash %d, %+v", s.Jail[0], s.JailCards[0], s.Cash[0], last)
	}
	if !slices.Contains(s.legal(), "roll") {
		t.Fatalf("freed players roll: %v", s.legal())
	}
}

func TestJailFreeCardOnlyInJailAndOnlyIfHeld(t *testing.T) {
	s := game(2)
	inJail(s, 0)
	if slices.Contains(s.legal(), "jail-card") {
		t.Fatal("no card held")
	}
	s.JailCards[0], s.Jail[0] = 1, 0
	if slices.Contains(s.legal(), "jail-card") {
		t.Fatal("not in jail")
	}
}

func TestHeldJailFreeCardIsSkipped(t *testing.T) {
	s := game(2)
	s.JailCards[1] = 1
	s.Deck[0], s.Deck[1] = cJailFree, cBankError
	rig(t, s, 3, 4)
	do(t, s, "roll")
	if s.Drawn != 2 || s.JailCards[0] != 0 || s.Cash[0] != startCash+50 {
		t.Fatalf("drawn %d, cards %v, cash %d", s.Drawn, s.JailCards, s.Cash[0])
	}
}

func TestUsedJailFreeCardCanBeDrawnAgain(t *testing.T) {
	s := game(2)
	draws(t, s, cJailFree)
	inJail(s, 0)
	do(t, s, "jail-card")
	s.Pos[1], s.Turn, s.Phase, s.Jail[1] = 0, 1, phaseRoll, 0
	draws2 := s.Drawn
	s.Deck[draws2%deckSize] = cJailFree
	rig(t, s, 3, 4)
	do(t, s, "roll")
	if s.JailCards[1] != 1 {
		t.Fatalf("the card should be back in the cycle: %v", s.JailCards)
	}
}

func TestBankruptReturnsTheJailFreeCard(t *testing.T) {
	s := game(3)
	s.Cash[0], s.JailCards[0] = 10, 1
	draws(t, s, cDinner)
	if !s.Out[0] || s.JailCards[0] != 0 {
		t.Fatalf("out %v cards %v", s.Out, s.JailCards)
	}
}

func TestThirdFailedRollSpendsTheCardBeforePayingTheFine(t *testing.T) {
	for _, held := range []int{1, 0} {
		s := game(2)
		inJail(s, 0)
		s.Jail[0], s.JailCards[0] = maxJail, held
		rig(t, s, 1, 2)
		do(t, s, "roll")
		wantCash := startCash - jailFine*(1-held)
		if s.Jail[0] != 0 || s.JailCards[0] != 0 || s.Cash[0] != wantCash || s.Pos[0] != jailSquare+3 {
			t.Fatalf("held %d: jail %d cards %d cash %d pos %d", held, s.Jail[0], s.JailCards[0], s.Cash[0], s.Pos[0])
		}
	}
}
