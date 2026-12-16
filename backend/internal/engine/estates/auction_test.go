package estates

import (
	"slices"
	"testing"
)

// landsOn3 puts player 0 on Slice Street (square 3, $60, unowned) and has them pass, so an auction starts.
func landsOn3(t *testing.T, n int) *State {
	t.Helper()
	s := game(n)
	rig(t, s, 1, 2)
	do(t, s, "roll")
	if s.Phase != phaseLand {
		t.Fatalf("expected an offer to buy, got phase %s", s.Phase)
	}
	do(t, s, "pass")
	return s
}

func kinds(s *State) (k []string) {
	for _, e := range s.Log {
		k = append(k, e.Kind)
	}
	return
}

func TestPassStartsAnAuction(t *testing.T) {
	s := landsOn3(t, 3)
	if s.Phase != phaseAuction || s.Auction == nil || s.Auction.Sq != 3 || s.Auction.Leader != -1 || s.Auction.Turn != 1 {
		t.Fatalf("%s %+v", s.Phase, s.Auction)
	}
	if !slices.Equal(s.legal(), []string{"fold", "bid:10"}) {
		t.Fatalf("legal %v", s.legal())
	}
	if c, _ := New().SideToMove(s.String()); c != s.Seats[1] {
		t.Fatalf("the bidder moves, not the roller: %s", c)
	}
}

func TestUnaffordablePropertyGoesStraightToAuction(t *testing.T) {
	s := game(2)
	s.Cash[0] = 50
	rig(t, s, 1, 2)
	do(t, s, "roll")
	if s.Phase != phaseAuction || s.Auction.Sq != 3 {
		t.Fatalf("%s %+v", s.Phase, s.Auction)
	}
}

func TestHighestBidderWins(t *testing.T) {
	s := landsOn3(t, 3)
	do(t, s, "bid:50", "bid:80", "fold", "fold") // seats 1, 2, then the roller (0), then seat 1 again
	if s.Auction != nil || s.Owner[3] != 2 || s.Cash[2] != startCash-80 {
		t.Fatalf("owner %d cash %d auction %+v", s.Owner[3], s.Cash[2], s.Auction)
	}
	want := []string{"auction", "bidder", "bid", "bidder", "bid", "bidder", "fold", "bidder", "fold", "auctionend", "buy"}
	got := kinds(s)
	if i := slices.Index(got, "auction"); i < 0 || !slices.Equal(got[i:i+len(want)], want) {
		t.Fatalf("events %v", got)
	}
	if e := s.Log[len(s.Log)-1]; e.Kind == "buy" && (e.P != 2 || e.Amount != 80 || e.Why != "auction") {
		t.Fatalf("buy %+v", e)
	}
	if s.Phase == phaseAuction {
		t.Fatal("the turn must go on")
	}
}

func TestNobodyBidsLeavesTheSquareWithTheBank(t *testing.T) {
	s := landsOn3(t, 3)
	do(t, s, "fold", "fold", "fold")
	if s.Auction != nil || s.Owner[3] != -1 || s.Cash[0] != startCash {
		t.Fatalf("owner %d auction %+v", s.Owner[3], s.Auction)
	}
}

func TestLastBidderStillHasToBidOrFold(t *testing.T) {
	s := landsOn3(t, 3)
	do(t, s, "fold", "fold") // seats 1 and 2 are out; the roller is alone and has not bid
	if s.Phase != phaseAuction || s.Auction.Turn != 0 {
		t.Fatalf("%s %+v", s.Phase, s.Auction)
	}
	do(t, s, "bid:10")
	if s.Owner[3] != 0 || s.Cash[0] != startCash-10 {
		t.Fatalf("owner %d cash %d", s.Owner[3], s.Cash[0])
	}
}

func TestBidLimits(t *testing.T) {
	s := landsOn3(t, 2)
	for _, bad := range []string{"bid:5", "bid:15", "bid:0", "bid:-10", "bid:99990", "bid:x", "buy", "roll", "build:1"} {
		if err := s.apply(bad); err == nil {
			t.Fatalf("%q should be refused", bad)
		}
	}
	do(t, s, "bid:10")
	if err := s.apply("bid:10"); err == nil {
		t.Fatal("a bid must beat the last one") // seat 0 now has to answer a bid of 10
	}
}

func TestBrokeBidderIsFoldedAtOnce(t *testing.T) {
	s := game(3)
	s.Cash[1] = 5
	rig(t, s, 1, 2)
	do(t, s, "roll", "pass")
	if s.Auction.In[1] || s.Auction.Turn != 2 {
		t.Fatalf("%+v", s.Auction)
	}
	var folded bool
	for _, e := range s.Log {
		folded = folded || e.Kind == "fold" && e.P == 1 && e.Why == "cannot raise"
	}
	if !folded {
		t.Fatalf("events %v", kinds(s))
	}
}

func TestBidBeyondWhatYouHoldIsRefused(t *testing.T) {
	s := landsOn3(t, 2)
	s.Cash[1] = 40
	if err := s.apply("bid:50"); err == nil {
		t.Fatal("seat 1 holds $40")
	}
	do(t, s, "bid:40")
	if s.Cash[1] != 40 {
		t.Fatal("the money moves only when the auction is won")
	}
}

func TestAIAuctionBidsStopAtTheirValuation(t *testing.T) {
	s := game(3)
	s.Turn = 0
	if v := s.valuation(1, 3); v < 10 || v > 60*13/10 {
		t.Fatalf("a plain street is worth about its price: %d", v)
	}
	own(s, 1, 1) // seat 1 owns one brown, so square 3 completes its set
	if v := s.valuation(1, 3); v != 60*13/10/10*10 {
		t.Fatalf("completing a set is worth 30%% more: %d", v)
	}
	own(s, 1)
	s.Cash[1] = 100
	if v := s.valuation(1, 3); v > 100-reserve && v != 0 {
		t.Fatalf("never more than cash minus the reserve: %d", v)
	}
}
