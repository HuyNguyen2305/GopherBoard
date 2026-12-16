package estates

import (
	"encoding/json"
	"fmt"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine"
)

const (
	startCash = 1500
	goPay     = 200
	jailFine  = 50
	maxJail   = 3   // the third failed roll pays the fine and moves
	maxRounds = 100 // after this many rounds the richest player wins
)

// Phases of a turn.
const (
	phaseRoll    = "roll"    // waiting for the roll (or, in jail, to pay); building and mortgages are open
	phaseLand    = "land"    // on an unowned property: buy it or pass
	phaseAfter   = "after"   // rolled and settled: spend, or end the turn
	phaseAuction = "auction" // a property is being auctioned; Auction.Turn is the bidder to act
)

// State is the whole game. It is the position: it travels as JSON, so it can be
// stored and sent to the browser as is. The dice are rolled from Rng, which every
// roll advances, so the same moves from the same position give the same game.
type State struct {
	Seats     []engine.Color `json:"seats"` // in turn order
	Turn      int            `json:"turn"`
	Phase     string         `json:"phase"`
	Round     int            `json:"round"` // starts at 1
	Cash      []int          `json:"cash"`
	Pos       []int          `json:"pos"`
	Jail      []int          `json:"jail"`   // 0 free; 1 to 3 is the try number the next roll will be
	Out       []bool         `json:"out"`    // bankrupt
	Owner     []int          `json:"owner"`  // per square: a seat index, or -1 for the bank
	Houses    []int          `json:"houses"` // per square: 0 to 4 houses, 5 is a hotel
	Mort      []bool         `json:"mort"`
	Doubles   int            `json:"doubles"` // doubles rolled in a row this turn
	Dice      [2]int         `json:"dice"`    // the last roll
	Rng       uint64         `json:"rng"`
	Log       []Event        `json:"log"`       // the last logKeep events, oldest first
	Seq       int            `json:"seq"`       // Seq of the newest event
	Deck      []int          `json:"deck"`      // Fortune cards in draw order; hidden from the browser
	Drawn     int            `json:"drawn"`     // cards drawn so far; the deck is read round and round
	Flow      []Flow         `json:"flow"`      // per seat: money in and out by category (stats.go)
	Worth     [][]int        `json:"worth"`     // net worth of every seat at the start of each round
	Auction   *Auction       `json:"auction"`   // the property on the block, or nil
	JailCards []int          `json:"jailcards"` // per seat: Get Out of Jail Free cards held (there is one in the deck)
}

func newState(seats []engine.Color, first int, seed uint64) *State {
	n := len(seats)
	s := &State{
		Seats: seats, Turn: first, Phase: phaseRoll, Round: 1,
		Cash: make([]int, n), Pos: make([]int, n), Jail: make([]int, n), Out: make([]bool, n),
		Owner: make([]int, Squares), Houses: make([]int, Squares), Mort: make([]bool, Squares),
		Rng: seed, Deck: shuffledDeck(seed),
	}
	for i := range s.Cash {
		s.Cash[i] = startCash
	}
	s.Flow, s.JailCards = make([]Flow, n), make([]int, n)
	for i := range s.Owner {
		s.Owner[i] = -1
	}
	s.recordWorth()
	return s
}

func parse(pos string) (*State, error) {
	var s State
	if err := json.Unmarshal([]byte(pos), &s); err != nil {
		return nil, fmt.Errorf("estates: bad position: %w", err)
	}
	n := len(s.Seats)
	ok := n >= 2 && n <= 4 && s.Turn >= 0 && s.Turn < n && s.Round >= 1 &&
		len(s.Cash) == n && len(s.Pos) == n && len(s.Jail) == n && len(s.Out) == n &&
		len(s.Owner) == Squares && len(s.Houses) == Squares && len(s.Mort) == Squares &&
		(s.Phase == phaseRoll || s.Phase == phaseLand || s.Phase == phaseAfter || s.Phase == phaseAuction && s.Auction != nil &&
			s.Auction.Turn >= 0 && s.Auction.Turn < n && len(s.Auction.In) == n && s.Auction.Sq >= 0 && s.Auction.Sq < Squares)
	for i := 0; ok && i < n; i++ {
		ok = s.Pos[i] >= 0 && s.Pos[i] < Squares && s.Jail[i] >= 0 && s.Jail[i] <= maxJail
	}
	for i := 0; ok && i < Squares; i++ {
		ok = s.Owner[i] >= -1 && s.Owner[i] < n && s.Houses[i] >= 0 && s.Houses[i] <= 5
	}
	if ok && len(s.Deck) != 0 && len(s.Deck) != deckSize {
		ok = false
	}
	if !ok {
		return nil, fmt.Errorf("estates: impossible position")
	}
	if len(s.Deck) == 0 { // a game stored before the cards: give it a deck, the same one every time
		s.Deck = shuffledDeck(s.Rng)
	}
	if len(s.Flow) != n { // before the books: start them now (the old money is not reconstructed)
		s.Flow = make([]Flow, n)
	}
	if len(s.JailCards) != n {
		s.JailCards = make([]int, n)
	}
	if len(s.Worth) == 0 {
		s.recordWorth()
	}
	return &s, nil
}

func (s *State) String() string {
	b, _ := json.Marshal(s)
	return string(b)
}

// next is splitmix64: a small, well mixed generator whose whole state is one number.
func (s *State) next() uint64 {
	s.Rng += 0x9e3779b97f4a7c15
	z := s.Rng
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

func (s *State) die() int { return int(s.next()%6) + 1 }

func (s *State) active() (n, last int) {
	for i, out := range s.Out {
		if !out {
			n++
			last = i
		}
	}
	return
}

func (s *State) over() bool {
	n, _ := s.active()
	return n <= 1 || s.Round > maxRounds
}

// netWorth is cash plus what the bank would pay for the player's properties and buildings.
func (s *State) netWorth(p int) int {
	w := s.Cash[p]
	for sq, o := range s.Owner {
		if o != p {
			continue
		}
		if s.Mort[sq] {
			w += Board[sq].Price / 2
		} else {
			w += Board[sq].Price
		}
		w += s.Houses[sq] * Board[sq].House
	}
	return w
}

// result says whether play has ended and who won (-1 for an exact tie in net worth).
func (s *State) result() (winner int, over bool) {
	if !s.over() {
		return -1, false
	}
	if n, last := s.active(); n == 1 {
		return last, true
	}
	winner, best := -1, -1
	for p := range s.Seats {
		if s.Out[p] {
			continue
		}
		switch w := s.netWorth(p); {
		case w > best:
			winner, best = p, w
		case w == best:
			winner = -1
		}
	}
	return winner, true
}

// ownsGroup reports whether player p owns every street of colour group g.
func (s *State) ownsGroup(p, g int) bool {
	for _, sq := range group[g] {
		if s.Owner[sq] != p {
			return false
		}
	}
	return true
}

// houseRange is the fewest and the most houses on the streets of g.
func (s *State) houseRange(g int) (lo, hi int) {
	lo = 5
	for _, sq := range group[g] {
		lo, hi = min(lo, s.Houses[sq]), max(hi, s.Houses[sq])
	}
	return
}

func (s *State) groupMortgaged(g int) bool {
	for _, sq := range group[g] {
		if s.Mort[sq] {
			return true
		}
	}
	return false
}

// kindOwned counts the squares of one kind (railroads, utilities) that p owns.
func (s *State) kindOwned(p int, k Kind) (n int) {
	for sq, o := range s.Owner {
		if o == p && Board[sq].Kind == k {
			n++
		}
	}
	return
}

// rent is what a player landing on square sq owes its owner right now.
func (s *State) rent(sq int) int {
	b, o := Board[sq], s.Owner[sq]
	if o < 0 || s.Mort[sq] {
		return 0
	}
	switch b.Kind {
	case KProp:
		if h := s.Houses[sq]; h > 0 {
			return b.Rent[h]
		}
		if s.ownsGroup(o, b.Group) {
			return 2 * b.Rent[0] // a full colour set doubles the rent of bare streets
		}
		return b.Rent[0]
	case KRail:
		return 25 << (s.kindOwned(o, KRail) - 1)
	case KUtil:
		if s.kindOwned(o, KUtil) == 2 {
			return 10 * (s.Dice[0] + s.Dice[1])
		}
		return 4 * (s.Dice[0] + s.Dice[1])
	}
	return 0
}
