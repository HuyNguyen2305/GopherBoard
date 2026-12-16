package estates

import "strings"

// Where money comes from and where it goes. Every cash change is an event, so emit keeps these
// books and they cannot drift from the log: cash = startCash + sum(In) - sum(Out), for every seat.
const (
	cSalary    = iota // passing Go
	cRent             // rent between players
	cCards            // Fortune cards
	cSales            // houses sold back and mortgage loans: money raised from the bank
	cTax              // taxes and the jail fine
	cProperty         // properties bought
	cBuildings        // houses built and mortgages lifted
	flowCats
)

// flowNames is the browser's FLOW_CATS (estates.ts), in the same order.
var flowNames = [flowCats]string{"salary", "rent", "cards", "sales", "tax", "property", "buildings"}

// Flow is one seat's money in and out, by category.
type Flow struct {
	In  [flowCats]int `json:"in"`
	Out [flowCats]int `json:"out"`
}

// track adds a money event to the books.
func (s *State) track(e Event) {
	switch e.Kind {
	case "collect":
		if e.Why == "passing Go" {
			s.Flow[e.P].In[cSalary] += e.Amount
		} else {
			s.Flow[e.P].In[cCards] += e.Amount
		}
	case "pay":
		c := cTax
		switch {
		case strings.HasPrefix(e.Why, "rent"):
			c = cRent
		case strings.HasPrefix(e.Why, "Fortune"):
			c = cCards
		}
		s.Flow[e.P].Out[c] += e.Amount
		if e.To >= 0 {
			s.Flow[e.To].In[c] += e.Amount
		}
	case "buy":
		s.Flow[e.P].Out[cProperty] += e.Amount
	case "build", "unmortgage":
		s.Flow[e.P].Out[cBuildings] += e.Amount
	case "sell", "mortgage":
		s.Flow[e.P].In[cSales] += e.Amount
	}
}

// recordWorth adds a row to Worth: every seat's net worth at the start of a round (0 once bankrupt).
func (s *State) recordWorth() {
	row := make([]int, len(s.Seats))
	for p := range row {
		if !s.Out[p] {
			row[p] = s.netWorth(p)
		}
	}
	s.Worth = append(s.Worth, row)
}
