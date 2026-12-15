// Package estates implements a property-trading game in the Monopoly style, on a
// board of our own: 40 squares, money, rent, houses and hotels, jail, bankruptcy.
//
// Version 1 leaves out trading, auctions and the two card decks (their squares
// are inert "Fortune" squares for now), and pays debts automatically: a player
// who owes more than they hold has houses sold and properties mortgaged until the
// debt is covered, and goes bankrupt if it still is not.
package estates

// Kind says what a square does.
type Kind uint8

const (
	KGo Kind = iota
	KProp
	KRail
	KUtil
	KTax
	KFortune // a placeholder for the card decks, which come later
	KJail
	KGoJail
	KParking
)

// Colour groups of the street squares.
const (
	Brown = iota
	LightBlue
	Pink
	Orange
	Red
	Yellow
	Green
	DarkBlue
	groups
)

const Squares = 40

// Square is one place on the board.
type Square struct {
	Name  string
	Kind  Kind
	Group int    // colour group of a KProp, else -1
	Price int    // to buy, for KProp, KRail and KUtil
	House int    // cost of one house (a hotel is the fifth)
	Rent  [6]int // rent with 0 to 4 houses, then a hotel
	Tax   int    // for KTax
}

func street(name string, group, price, house int, rent [6]int) Square {
	return Square{Name: name, Kind: KProp, Group: group, Price: price, House: house, Rent: rent}
}
func plain(name string, k Kind) Square { return Square{Name: name, Kind: k, Group: -1} }
func station(name string) Square       { return Square{Name: name, Kind: KRail, Group: -1, Price: 200} }
func utility(name string) Square       { return Square{Name: name, Kind: KUtil, Group: -1, Price: 150} }
func tax(name string, amount int) Square {
	return Square{Name: name, Kind: KTax, Group: -1, Tax: amount}
}

// Board is the same for every game. The frontend has a copy of the names and prices
// (frontend/src/estates.ts): change both together.
var Board = [Squares]Square{
	plain("Go", KGo),
	street("Pointer Lane", Brown, 60, 50, [6]int{2, 10, 30, 90, 160, 250}),
	plain("Fortune", KFortune),
	street("Slice Street", Brown, 60, 50, [6]int{4, 20, 60, 180, 320, 450}),
	tax("Income Tax", 200),
	station("Channel Station"),
	street("Mutex Mews", LightBlue, 100, 50, [6]int{6, 30, 90, 270, 400, 550}),
	plain("Fortune", KFortune),
	street("Select Square", LightBlue, 100, 50, [6]int{6, 30, 90, 270, 400, 550}),
	street("Range Road", LightBlue, 120, 50, [6]int{8, 40, 100, 300, 450, 600}),
	plain("Jail", KJail),
	street("Gopher Gardens", Pink, 140, 100, [6]int{10, 50, 150, 450, 625, 750}),
	utility("Power Station"),
	street("Buffer Boulevard", Pink, 140, 100, [6]int{10, 50, 150, 450, 625, 750}),
	street("Worker Way", Pink, 160, 100, [6]int{12, 60, 180, 500, 700, 900}),
	station("Goroutine Station"),
	street("Context Court", Orange, 180, 100, [6]int{14, 70, 200, 550, 750, 950}),
	plain("Fortune", KFortune),
	street("Deadline Drive", Orange, 180, 100, [6]int{14, 70, 200, 550, 750, 950}),
	street("Timeout Terrace", Orange, 200, 100, [6]int{16, 80, 220, 600, 800, 1000}),
	plain("Free Parking", KParking),
	street("Closure Crescent", Red, 220, 150, [6]int{18, 90, 250, 700, 875, 1050}),
	plain("Fortune", KFortune),
	street("Defer Drive", Red, 220, 150, [6]int{18, 90, 250, 700, 875, 1050}),
	street("Panic Place", Red, 240, 150, [6]int{20, 100, 300, 750, 925, 1100}),
	station("Runtime Railway"),
	street("Package Plaza", Yellow, 260, 150, [6]int{22, 110, 330, 800, 975, 1150}),
	street("Import Avenue", Yellow, 260, 150, [6]int{22, 110, 330, 800, 975, 1150}),
	utility("Water Works"),
	street("Export Way", Yellow, 280, 150, [6]int{24, 120, 360, 850, 1025, 1200}),
	plain("Go to Jail", KGoJail),
	street("Binary Boulevard", Green, 300, 200, [6]int{26, 130, 390, 900, 1100, 1275}),
	street("Linker Lane", Green, 300, 200, [6]int{26, 130, 390, 900, 1100, 1275}),
	plain("Fortune", KFortune),
	street("Generics Grove", Green, 320, 200, [6]int{28, 150, 450, 1000, 1200, 1400}),
	station("Stdlib Station"),
	plain("Fortune", KFortune),
	street("Main Street", DarkBlue, 350, 200, [6]int{35, 175, 500, 1100, 1300, 1500}),
	tax("Luxury Tax", 100),
	street("Gopher Heights", DarkBlue, 400, 200, [6]int{50, 200, 600, 1400, 1700, 2000}),
}

// group lists the squares of each colour group, built once at start-up.
var group = func() [groups][]int {
	var g [groups][]int
	for i, s := range Board {
		if s.Kind == KProp {
			g[s.Group] = append(g[s.Group], i)
		}
	}
	return g
}()

const jailSquare = 10
