package estates

import (
	"slices"
	"strconv"
	"strings"
)

// The AI is a set of rules of thumb, not a search: the dice make a deep search cost a lot for
// little gain. It keeps a cash reserve for rent, buys what it can afford, finishes colour
// sets, builds evenly while it can keep the reserve, and pays the fine early in the game.
const (
	reserve       = 150 // cash it keeps after buying a property
	buildReserve  = 250 // cash it keeps after building
	freeReserve   = 400 // cash it wants before lifting a mortgage
	earlyGameEnds = 40  // rounds in which leaving jail is worth the fine
)

// completes reports whether buying square sq would give p every street of its colour.
func (s *State) completes(p, sq int) bool {
	b := Board[sq]
	if b.Kind != KProp {
		return false
	}
	for _, o := range group[b.Group] {
		if o != sq && s.Owner[o] != p {
			return false
		}
	}
	return true
}

// choose picks one of the legal moves for the player to move.
func (s *State) choose(moves []string) string {
	if s.Phase == phaseAuction {
		return s.chooseBid(moves)
	}
	p := s.Turn
	cash := s.Cash[p]
	if s.Phase == phaseLand {
		sq := s.Pos[p]
		price := Board[sq].Price
		if slices.Contains(moves, "buy") && (cash-price >= reserve || s.completes(p, sq)) {
			return "buy"
		}
		return "pass"
	}

	// Spend first: the building with the most rent gained for its cost, or lift a mortgage.
	best, bestGain := "", 0.0
	for _, m := range moves {
		verb, arg, _ := strings.Cut(m, ":")
		sq, _ := strconv.Atoi(arg)
		switch verb {
		case "build":
			b := Board[sq]
			if cash-b.House < buildReserve {
				continue
			}
			if gain := float64(b.Rent[s.Houses[sq]+1]-b.Rent[s.Houses[sq]]) / float64(b.House); gain > bestGain {
				best, bestGain = m, gain
			}
		case "unmortgage":
			if cash-unmortgageCost(sq) >= freeReserve && bestGain < 0.01 {
				best, bestGain = m, 0.01
			}
		}
	}
	if best != "" {
		return best
	}
	if s.Phase == phaseRoll {
		if slices.Contains(moves, "jail-card") {
			return "jail-card" // free, so always better than paying the fine
		}
		if slices.Contains(moves, "jail-pay") && cash >= 500 && s.Round <= earlyGameEnds {
			return "jail-pay"
		}
		return "roll"
	}
	return "end"
}
