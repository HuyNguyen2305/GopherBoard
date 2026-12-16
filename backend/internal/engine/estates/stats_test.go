package estates

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

func total(a [flowCats]int) (n int) {
	for _, v := range a {
		n += v
	}
	return
}

// The books must balance: what a seat holds is what it started with, plus all it took in, minus all it paid out.
func TestFlowAddsUp(t *testing.T) {
	e := New()
	for g := 0; g < 30; g++ {
		pos := e.StartPositionFor(seatOrder[:2+g%3])
		for n := 0; n < 20000; n++ {
			if st, _ := e.Status(pos); st != engine.StatusOngoing {
				break
			}
			res, _ := e.BestMove(context.Background(), pos)
			pos, _ = e.Apply(pos, res.Move)
			s, _ := parse(pos)
			for p := range s.Seats {
				if got := startCash + total(s.Flow[p].In) - total(s.Flow[p].Out); got != s.Cash[p] {
					t.Fatalf("game %d seat %d: cash %d but the books say %d (%+v)", g, p, s.Cash[p], got, s.Flow[p])
				}
			}
		}
	}
}

func TestFlowCategories(t *testing.T) {
	s := game(2)
	own(s, 1, 3)
	rig(t, s, 1, 2) // 0 + 3 = Slice Street
	do(t, s, "roll")
	if s.Flow[0].Out[cRent] != 4 || s.Flow[1].In[cRent] != 4 {
		t.Fatalf("rent: %+v %+v", s.Flow[0], s.Flow[1])
	}

	s = game(2)
	s.Pos[0] = 38
	rig(t, s, 1, 2) // past Go to Pointer Lane, which is for sale
	do(t, s, "roll")
	if s.Flow[0].In[cSalary] != goPay {
		t.Fatalf("salary: %+v", s.Flow[0])
	}
	do(t, s, "buy")
	if s.Flow[0].Out[cProperty] != 60 {
		t.Fatalf("property: %+v", s.Flow[0])
	}

	s = game(2)
	rig(t, s, 1, 3) // Income Tax
	do(t, s, "roll")
	if s.Flow[0].Out[cTax] != 200 {
		t.Fatalf("tax: %+v", s.Flow[0])
	}

	s = game(2)
	own(s, 0, 1, 3)
	do(t, s, "build:1")
	if s.Flow[0].Out[cBuildings] != 50 {
		t.Fatalf("building: %+v", s.Flow[0])
	}
	do(t, s, "sell:1")
	if s.Flow[0].In[cSales] != 25 {
		t.Fatalf("sale: %+v", s.Flow[0])
	}
	do(t, s, "mortgage:3")
	if s.Flow[0].In[cSales] != 55 {
		t.Fatalf("mortgage loan counts as money raised: %+v", s.Flow[0])
	}

	s = game(2)
	draws(t, s, cBankError)
	if s.Flow[0].In[cCards] != 50 {
		t.Fatalf("cards: %+v", s.Flow[0])
	}
}

func TestWorthGrowsByRound(t *testing.T) {
	e := New()
	pos := e.StartPositionFor(seatOrder[:3])
	s, _ := parse(pos)
	if len(s.Worth) != 1 || s.Worth[0][0] != startCash || len(s.Worth[0]) != 3 {
		t.Fatalf("round one: %v", s.Worth)
	}
	for n := 0; n < 400; n++ {
		if st, _ := e.Status(pos); st != engine.StatusOngoing {
			break
		}
		res, _ := e.BestMove(context.Background(), pos)
		pos, _ = e.Apply(pos, res.Move)
	}
	s, _ = parse(pos)
	if s.Round < 3 || len(s.Worth) != s.Round {
		t.Fatalf("round %d but %d rows", s.Round, len(s.Worth))
	}
}

func TestOldPositionGetsFlowAndWorth(t *testing.T) {
	var m map[string]any
	_ = json.Unmarshal([]byte(New().StartPosition()), &m)
	delete(m, "flow")
	delete(m, "worth")
	b, _ := json.Marshal(m)
	s, err := parse(string(b))
	if err != nil || len(s.Flow) != len(s.Seats) || len(s.Worth) != 1 {
		t.Fatalf("%v flow %v worth %v", err, s.Flow, s.Worth)
	}
	if err := s.apply("roll"); err != nil {
		t.Fatal(err)
	}
}
