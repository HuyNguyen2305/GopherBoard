package estates

// logKeep is how many recent events a position carries. The browser plays the ones it has
// not seen (by Seq), so this only has to cover a few moves made between two updates.
const logKeep = 40

// Event is one thing that happened, in the words a ledger needs. Every change to money,
// position, ownership or turn goes through emit, so replaying events rebuilds the position.
//
// Kinds: roll{P,Dice} move{P,Sq(from),To} collect{P,Amount,Why} (bank pays P)
// pay{P,To,Amount,Why} (To -1 is the bank; Amount is what actually moved)
// buy build sell mortgage unmortgage {P,Sq,Amount} jail{P} jailtry{P} free{P}
// bankrupt{P,To} (everything P owns goes to To, or back to the bank) turn{P}
// auction{P,Sq} (P landed on it) bidder{P} (P is to act) bid{P,Amount} fold{P} auctionend{Sq} (a sale then follows as
// buy with Why "auction") card{P,Card,Why=the card text} keepcard{P} (a Get Out of Jail Free card kept; free with Why "card" spends it) win{P} (-1 for a tie).
//
// Integers are never omitted: 0 is a real seat and a real square.
type Event struct {
	Seq    int    `json:"seq"`
	Kind   string `json:"kind"`
	P      int    `json:"p"`
	To     int    `json:"to"`
	Sq     int    `json:"sq"`
	Amount int    `json:"amount"`
	Card   int    `json:"card"`
	Why    string `json:"why"`
	Dice   [2]int `json:"dice"`
}

func (s *State) emit(e Event) {
	s.Seq++
	e.Seq = s.Seq
	s.track(e)
	s.Log = append(s.Log, e)
	if len(s.Log) > logKeep {
		s.Log = s.Log[len(s.Log)-logKeep:]
	}
}
