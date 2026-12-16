package estates

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

// bidStep is the smallest raise, and every bid is a multiple of it.
const bidStep = 10

// Auction is a property up for sale to the highest bidder. It starts when the player who landed on it
// passes, or cannot afford it. Players bid in seat order starting after the one who landed (who
// comes last); a player who cannot raise is folded at once. It ends when one bidder is left who has
// bid, or when everyone has folded (then the bank keeps the square).
type Auction struct {
	Sq     int    `json:"sq"`
	Bid    int    `json:"bid"`    // the highest bid so far, 0 before the first
	Leader int    `json:"leader"` // who made it, -1 before the first
	Turn   int    `json:"turn"`   // the bidder to act
	In     []bool `json:"in"`     // who is still bidding
}

// mover is the seat that must act: the bidder during an auction, else whose turn it is.
func (s *State) mover() int {
	if s.Phase == phaseAuction {
		return s.Auction.Turn
	}
	return s.Turn
}

func (s *State) startAuction(sq int) {
	a := &Auction{Sq: sq, Leader: -1, Turn: s.Turn, In: make([]bool, len(s.Seats))}
	for p := range a.In {
		a.In[p] = !s.Out[p]
	}
	s.Auction, s.Phase = a, phaseAuction
	s.emit(Event{Kind: "auction", P: s.Turn, Sq: sq})
	s.advanceAuction()
}

// advanceAuction hands the turn to the next bidder who can still raise (folding those who cannot), or
// settles the auction when it is decided.
func (s *State) advanceAuction() {
	a := s.Auction
	n := len(s.Seats)
	for {
		left := 0
		for _, in := range a.In {
			if in {
				left++
			}
		}
		if left == 0 || left == 1 && a.Leader >= 0 && a.In[a.Leader] {
			s.endAuction()
			return
		}
		next := -1
		for k := 1; k <= n; k++ {
			if q := (a.Turn + k) % n; a.In[q] && q != a.Leader {
				next = q
				break
			}
		}
		if next < 0 { // cannot happen while the check above holds; ending beats a panic
			s.endAuction()
			return
		}
		a.Turn = next
		if s.Cash[next] >= a.Bid+bidStep {
			s.emit(Event{Kind: "bidder", P: next})
			return
		}
		a.In[next] = false
		s.emit(Event{Kind: "fold", P: next, Why: "cannot raise"})
	}
}

func (s *State) endAuction() {
	a := s.Auction
	s.Auction = nil
	s.emit(Event{Kind: "auctionend", Sq: a.Sq})
	if a.Leader >= 0 {
		s.Cash[a.Leader] -= a.Bid
		s.Owner[a.Sq] = a.Leader
		s.emit(Event{Kind: "buy", P: a.Leader, Sq: a.Sq, Amount: a.Bid, Why: "auction"})
	}
	s.settle() // the player who landed carries on as if they had simply passed
}

func (s *State) applyAuction(move string) error {
	a := s.Auction
	p := a.Turn
	verb, arg, _ := strings.Cut(move, ":")
	switch verb {
	case "fold":
		a.In[p] = false
		s.emit(Event{Kind: "fold", P: p})
	case "bid":
		n, err := strconv.Atoi(arg)
		if err != nil || n < a.Bid+bidStep || n%bidStep != 0 || n > s.Cash[p] {
			return fmt.Errorf("%w: %q", engine.ErrIllegalMove, move)
		}
		a.Bid, a.Leader = n, p
		s.emit(Event{Kind: "bid", P: p, Amount: n})
	default:
		return fmt.Errorf("%w: %q", engine.ErrIllegalMove, move)
	}
	s.advanceAuction()
	return nil
}

// auctionMoves is what the bidder can do. Any multiple of bidStep up to their cash is allowed; the list
// holds the smallest raise (the browser builds the others from the position).
func (s *State) auctionMoves() []string {
	a := s.Auction
	m := []string{"fold"}
	if s.Cash[a.Turn] >= a.Bid+bidStep {
		m = append(m, "bid:"+strconv.Itoa(a.Bid+bidStep))
	}
	return m
}

// valuation is the most seat p will pay for square sq: the price, 30% more if it completes p's colour
// set or stops a rival who is one street short of one, never more than cash minus the reserve.
func (s *State) valuation(p, sq int) int {
	b := Board[sq]
	v := b.Price
	if s.completes(p, sq) || s.blocksRival(p, sq) {
		v = b.Price * 13 / 10
	}
	v = min(v, s.Cash[p]-reserve)
	return max(0, v/bidStep*bidStep)
}

// blocksRival reports whether another seat owns every other street of sq's colour.
func (s *State) blocksRival(p, sq int) bool {
	b := Board[sq]
	if b.Kind != KProp {
		return false
	}
	rival := -1
	for _, o := range group[b.Group] {
		if o == sq {
			continue
		}
		if s.Owner[o] < 0 || s.Owner[o] == p || rival >= 0 && s.Owner[o] != rival {
			return false
		}
		rival = s.Owner[o]
	}
	return rival >= 0
}

// chooseBid is the AI's turn in an auction: raise by a tenth of the price (at least one step) while
// that stays within its valuation, else bid what it still can, else fold.
func (s *State) chooseBid(moves []string) string {
	a := s.Auction
	p := a.Turn
	v := s.valuation(p, a.Sq)
	low := a.Bid + bidStep
	if low > v {
		return "fold"
	}
	step := max(bidStep, Board[a.Sq].Price/10/bidStep*bidStep)
	return "bid:" + strconv.Itoa(min(a.Bid+step, v))
}
