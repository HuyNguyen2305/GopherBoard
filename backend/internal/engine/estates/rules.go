package estates

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

func unmortgageCost(sq int) int { return (Board[sq].Price/2*11 + 9) / 10 } // the mortgage plus 10%, rounded up

// ---- what a player may do with their properties ----

func (s *State) canBuild(sq int) bool {
	b, p := Board[sq], s.Owner[sq]
	if b.Kind != KProp || p != s.Turn || !s.ownsGroup(p, b.Group) || s.groupMortgaged(b.Group) {
		return false
	}
	lo, _ := s.houseRange(b.Group)
	return s.Houses[sq] < 5 && s.Houses[sq] == lo && s.Cash[p] >= b.House // building evenly: always on a street with the fewest
}

func (s *State) canSell(sq int) bool {
	b := Board[sq]
	if b.Kind != KProp || s.Owner[sq] != s.Turn || s.Houses[sq] == 0 {
		return false
	}
	_, hi := s.houseRange(b.Group)
	return s.Houses[sq] == hi
}

func (s *State) canMortgage(sq int) bool {
	b := Board[sq]
	if s.Owner[sq] != s.Turn || s.Mort[sq] || b.Price == 0 {
		return false
	}
	if b.Kind == KProp {
		_, hi := s.houseRange(b.Group)
		return hi == 0 // no street of the colour may have houses
	}
	return true
}

func (s *State) canUnmortgage(sq int) bool {
	return s.Owner[sq] == s.Turn && s.Mort[sq] && s.Cash[s.Turn] >= unmortgageCost(sq)
}

// canSpend is true when there is something worth staying in the turn for: a house to build or a mortgage to lift.
func (s *State) canSpend() bool {
	for sq := 0; sq < Squares; sq++ {
		if s.canBuild(sq) || s.canUnmortgage(sq) {
			return true
		}
	}
	return false
}

func (s *State) options() []string {
	var m []string
	for sq := 0; sq < Squares; sq++ {
		if s.Owner[sq] != s.Turn {
			continue
		}
		for _, o := range []struct {
			verb string
			ok   bool
		}{{"build", s.canBuild(sq)}, {"sell", s.canSell(sq)}, {"mortgage", s.canMortgage(sq)}, {"unmortgage", s.canUnmortgage(sq)}} {
			if o.ok {
				m = append(m, o.verb+":"+strconv.Itoa(sq))
			}
		}
	}
	return m
}

func (s *State) legal() []string {
	if s.over() {
		return nil
	}
	if s.Phase == phaseAuction {
		return s.auctionMoves()
	}
	p := s.Turn
	var m []string
	switch s.Phase {
	case phaseLand:
		if s.Cash[p] >= Board[s.Pos[p]].Price {
			m = append(m, "buy")
		}
		return append(m, "pass")
	case phaseRoll:
		m = append(m, "roll")
		if s.Jail[p] > 0 && s.Cash[p] >= jailFine {
			m = append(m, "jail-pay")
		}
		if s.Jail[p] > 0 && s.JailCards[p] > 0 {
			m = append(m, "jail-card")
		}
	case phaseAfter:
		m = append(m, "end")
	}
	return append(m, s.options()...)
}

// ---- money ----

// houseToSell picks the street whose house the bank buys back first when a debt must be raised: the most built-up one.
func (s *State) houseToSell(p int) int {
	best := -1
	for sq := 0; sq < Squares; sq++ {
		b := Board[sq]
		if s.Owner[sq] != p || s.Houses[sq] == 0 {
			continue
		}
		if _, hi := s.houseRange(b.Group); s.Houses[sq] == hi && (best < 0 || s.Houses[sq] > s.Houses[best]) {
			best = sq
		}
	}
	return best
}

// raise sells houses (half price) and then mortgages properties, cheapest first,
// until p holds `need` or has nothing left to sell.
func (s *State) raise(p, need int) {
	for s.Cash[p] < need {
		if sq := s.houseToSell(p); sq >= 0 {
			s.Houses[sq]--
			s.Cash[p] += Board[sq].House / 2
			s.emit(Event{Kind: "sell", P: p, Sq: sq, Amount: Board[sq].House / 2})
			continue
		}
		pick := -1
		for sq := 0; sq < Squares; sq++ {
			if s.Owner[sq] == p && !s.Mort[sq] && Board[sq].Price > 0 && (pick < 0 || Board[sq].Price < Board[pick].Price) {
				pick = sq
			}
		}
		if pick < 0 {
			return
		}
		s.Mort[pick] = true
		s.Cash[p] += Board[pick].Price / 2
		s.emit(Event{Kind: "mortgage", P: p, Sq: pick, Amount: Board[pick].Price / 2})
	}
}

// pay moves amount from player p to `to` (a seat, or -1 for the bank). A player who cannot pay
// has their buildings sold and properties mortgaged first; if that is still not enough they go
// bankrupt: everything they have passes to the creditor (or back to the bank). It reports bankruptcy.
func (s *State) pay(p, to, amount int, why string) bool {
	if s.Cash[p] < amount {
		s.raise(p, amount)
	}
	if s.Cash[p] >= amount {
		s.Cash[p] -= amount
		if to >= 0 {
			s.Cash[to] += amount
		}
		if amount > 0 {
			s.emit(Event{Kind: "pay", P: p, To: to, Amount: amount, Why: why})
		}
		return false
	}
	if s.Cash[p] > 0 {
		s.emit(Event{Kind: "pay", P: p, To: to, Amount: s.Cash[p], Why: why}) // all they had
	}
	if to >= 0 {
		s.Cash[to] += s.Cash[p]
	}
	s.Cash[p] = 0
	for sq, o := range s.Owner {
		if o != p {
			continue
		}
		s.Houses[sq] = 0
		if to >= 0 {
			s.Owner[sq] = to // a mortgaged property stays mortgaged in its new hands
		} else {
			s.Owner[sq], s.Mort[sq] = -1, false
		}
	}
	s.Out[p], s.JailCards[p] = true, 0 // a held Get Out of Jail Free card goes back into the deck
	s.emit(Event{Kind: "bankrupt", P: p, To: to})
	return true
}

// ---- the turn ----

// endTurn hands the dice to the next player still in the game.
func (s *State) endTurn() {
	s.Doubles, s.Phase = 0, phaseRoll
	if s.over() {
		return
	}
	for {
		s.Turn = (s.Turn + 1) % len(s.Seats)
		if s.Turn == 0 {
			s.Round++
			s.recordWorth()
		}
		if !s.Out[s.Turn] {
			s.emit(Event{Kind: "turn", P: s.Turn})
			return
		}
	}
}

// settle decides what comes after a roll has been dealt with: roll again after doubles, stay to spend, or end the turn.
func (s *State) settle() {
	switch {
	case s.Doubles > 0 && s.Jail[s.Turn] == 0:
		s.Phase = phaseRoll
	case s.canSpend():
		s.Phase = phaseAfter
	default:
		s.endTurn()
	}
}

func (s *State) sendToJail() {
	p := s.Turn
	s.Pos[p], s.Jail[p] = jailSquare, 1
	s.emit(Event{Kind: "jail", P: p})
	s.endTurn()
}

func (s *State) move(steps int) {
	p := s.Turn
	from, at := s.Pos[p], s.Pos[p]+steps
	passed := at >= Squares
	if passed {
		s.Cash[p] += goPay // passing or landing on Go
		at -= Squares
	}
	s.Pos[p] = at
	s.emit(Event{Kind: "move", P: p, Sq: from, To: at})
	if passed {
		s.emit(Event{Kind: "collect", P: p, Amount: goPay, Why: "passing Go"})
	}
}

// land deals with the square the current player has just reached.
func (s *State) land() {
	p := s.Turn
	sq := s.Pos[p]
	b := Board[sq]
	switch b.Kind {
	case KGoJail:
		s.sendToJail()
		return
	case KFortune:
		s.draw()
		return
	case KTax:
		if s.pay(p, -1, b.Tax, b.Name) {
			s.endTurn()
			return
		}
	case KProp, KRail, KUtil:
		switch o := s.Owner[sq]; {
		case o < 0:
			if s.Cash[p] >= b.Price {
				s.Phase = phaseLand
				return
			}
			s.startAuction(sq) // cannot afford it: it goes to the highest bidder instead
			return
		case o != p:
			if s.pay(p, o, s.rent(sq), "rent, "+b.Name) {
				s.endTurn()
				return
			}
		}
	}
	s.settle()
}

func (s *State) roll() {
	p := s.Turn
	d1, d2 := s.die(), s.die()
	s.Dice = [2]int{d1, d2}
	s.emit(Event{Kind: "roll", P: p, Dice: s.Dice})
	double := d1 == d2
	switch {
	case s.Jail[p] > 0 && double:
		s.Jail[p] = 0 // doubles free you, but earn no extra roll
		s.emit(Event{Kind: "free", P: p})
	case s.Jail[p] > 0 && s.Jail[p] < maxJail:
		s.Jail[p]++
		s.emit(Event{Kind: "jailtry", P: p})
		s.endTurn()
		return
	case s.Jail[p] > 0: // the third try failed: a Get Out of Jail Free card is spent first, else the fine is paid, and the player moves
		s.Jail[p] = 0
		if s.JailCards[p] > 0 {
			s.JailCards[p]--
			s.emit(Event{Kind: "free", P: p, Why: "card"})
		} else {
			s.emit(Event{Kind: "free", P: p})
			if s.pay(p, -1, jailFine, "jail fine") {
				s.endTurn()
				return
			}
		}
	case double:
		if s.Doubles++; s.Doubles == 3 {
			s.sendToJail() // a third double in a row
			return
		}
	default:
		s.Doubles = 0
	}
	s.move(d1 + d2)
	s.land()
}

// apply plays one move, which must be legal.
func (s *State) apply(move string) error {
	if s.Phase == phaseAuction && !s.over() {
		if err := s.applyAuction(move); err != nil {
			return err
		}
		if w, over := s.result(); over {
			s.emit(Event{Kind: "win", P: w})
		}
		return nil
	}
	if !slices.Contains(s.legal(), move) {
		return fmt.Errorf("%w: %q", engine.ErrIllegalMove, move)
	}
	p := s.Turn
	verb, arg, _ := strings.Cut(move, ":")
	sq, _ := strconv.Atoi(arg)
	switch verb {
	case "roll":
		s.roll()
	case "jail-card":
		s.JailCards[p]--
		s.Jail[p] = 0
		s.emit(Event{Kind: "free", P: p, Why: "card"})
	case "jail-pay":
		s.pay(p, -1, jailFine, "jail fine")
		s.Jail[p] = 0
		s.emit(Event{Kind: "free", P: p})
	case "buy":
		at := s.Pos[p]
		s.Cash[p] -= Board[at].Price
		s.Owner[at] = p
		s.emit(Event{Kind: "buy", P: p, Sq: at, Amount: Board[at].Price})
		s.settle()
	case "pass":
		s.startAuction(s.Pos[p])
	case "end":
		s.endTurn()
	case "build":
		s.Cash[p] -= Board[sq].House
		s.Houses[sq]++
		s.emit(Event{Kind: "build", P: p, Sq: sq, Amount: Board[sq].House})
	case "sell":
		s.Houses[sq]--
		s.Cash[p] += Board[sq].House / 2
		s.emit(Event{Kind: "sell", P: p, Sq: sq, Amount: Board[sq].House / 2})
	case "mortgage":
		s.Mort[sq] = true
		s.Cash[p] += Board[sq].Price / 2
		s.emit(Event{Kind: "mortgage", P: p, Sq: sq, Amount: Board[sq].Price / 2})
	case "unmortgage":
		s.Mort[sq] = false
		s.Cash[p] -= unmortgageCost(sq)
		s.emit(Event{Kind: "unmortgage", P: p, Sq: sq, Amount: unmortgageCost(sq)})
	}
	if s.Phase == phaseAfter && !s.over() && !s.canSpend() && s.Turn == p {
		s.endTurn() // nothing left to spend on: no need to ask
	}
	if w, over := s.result(); over { // legal() is empty once over, so this runs once
		s.emit(Event{Kind: "win", P: w})
	}
	return nil
}
