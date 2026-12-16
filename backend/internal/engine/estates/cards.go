package estates

import "slices"

const deckSize = 16

// card is one Fortune card. Kind says what it does; Amount and Sq are its numbers.
// The text travels in the card event, so the browser keeps no copy.
type card struct {
	Kind   string
	Amount int
	Sq     int
	Text   string
}

var cards = [deckSize]card{
	{"collect", 50, 0, "Bank error in your favour. Collect $50."},
	{"collect", 100, 0, "Your pointer-lane blog goes viral. Collect $100."},
	{"collect", 150, 0, "A forgotten bond matures. Collect $150."},
	{"collect", 20, 0, "You find $20 in an old coat."},
	{"fine", 30, 0, "Parking at the gophers' gala. Pay $30."},
	{"fine", 50, 0, "Speeding on Range Road. Pay $50."},
	{"fine", 100, 0, "A flooded cellar. Pay the plumber $100."},
	{"jailfree", 0, 0, "Get Out of Jail Free. Keep this card until you need it."},
	{"goto", 0, 0, "Advance to Go. Collect $200."},
	{"goto", 0, 11, "Take a stroll to Gopher Gardens."},
	{"goto", 0, 5, "Catch the express to Channel Station."},
	{"back", 3, 0, "Go back three squares."},
	{"jail", 0, 0, "Go directly to Jail. Do not pass Go."},
	{"each-collect", 25, 0, "It is your birthday. Every player gives you $25."},
	{"each-pay", 25, 0, "You host the dinner. Pay each player $25."},
	{"repairs", 25, 0, "Street repairs: $25 for each house, $100 for each hotel."},
}

// shuffledDeck is a seeded Fisher-Yates shuffle. It uses its own generator copy, so drawing
// order never disturbs the dice, and the same seed always gives the same deck.
func shuffledDeck(seed uint64) []int {
	g := State{Rng: seed ^ 0xa5a5a5a5a5a5a5a5}
	d := make([]int, deckSize)
	for i := range d {
		d[i] = i
	}
	for i := deckSize - 1; i > 0; i-- {
		j := int(g.next() % uint64(i+1))
		d[i], d[j] = d[j], d[i]
	}
	return d
}

// draw takes the top card, shows it in the log, and plays it. The turn is settled when it returns,
// like land: the card may move the player, which lands them (and may draw again).
func (s *State) draw() {
	p := s.Turn
	n := s.Deck[s.Drawn%deckSize]
	s.Drawn++
	for cards[n].Kind == "jailfree" && slices.ContainsFunc(s.JailCards, func(k int) bool { return k > 0 }) {
		n = s.Deck[s.Drawn%deckSize] // someone already holds it: it is out of the deck until used
		s.Drawn++
	}
	c := cards[n]
	s.emit(Event{Kind: "card", P: p, Card: n, Why: c.Text})
	switch c.Kind {
	case "jailfree":
		s.JailCards[p]++
		s.emit(Event{Kind: "keepcard", P: p})
	case "collect":
		s.Cash[p] += c.Amount
		s.emit(Event{Kind: "collect", P: p, Amount: c.Amount, Why: "Fortune"})
	case "fine":
		if s.pay(p, -1, c.Amount, "Fortune") {
			s.endTurn()
			return
		}
	case "goto":
		s.move((c.Sq - s.Pos[p] + Squares) % Squares)
		s.land()
		return
	case "back":
		from := s.Pos[p]
		s.Pos[p] = (from - c.Amount + Squares) % Squares
		s.emit(Event{Kind: "move", P: p, Sq: from, To: s.Pos[p]})
		s.land()
		return
	case "jail":
		s.sendToJail()
		return
	case "each-collect":
		for o := range s.Seats {
			if o != p && !s.Out[o] {
				s.pay(o, p, c.Amount, "Fortune")
			}
		}
	case "each-pay":
		for o := range s.Seats {
			if o != p && !s.Out[o] && s.pay(p, o, c.Amount, "Fortune") {
				s.endTurn()
				return
			}
		}
	case "repairs":
		fee := 0
		for sq, o := range s.Owner {
			if o == p {
				if h := s.Houses[sq]; h == 5 {
					fee += 4 * c.Amount
				} else {
					fee += h * c.Amount
				}
			}
		}
		if fee > 0 && s.pay(p, -1, fee, "Fortune repairs") {
			s.endTurn()
			return
		}
	}
	if s.over() {
		s.endTurn()
		return
	}
	s.settle()
}
