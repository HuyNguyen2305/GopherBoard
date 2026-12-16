/** The four colours at an estates table (declared here so the node tests need nothing from the browser code). */
type Seat = 'red' | 'blue' | 'yellow' | 'green'

// Mirrors backend/internal/engine/estates: same board, same JSON position, same moves.
// The board data below is generated from board.go; change both together.

export type Kind = 'go' | 'prop' | 'rail' | 'util' | 'tax' | 'fortune' | 'jail' | 'gojail' | 'parking'

export interface Square {
  name: string
  kind: Kind
  group?: number // colour group of a street
  price?: number
  house?: number // cost of one house (a hotel is the fifth)
  rent?: number[] // with 0 to 4 houses, then a hotel
  tax?: number
}

/** What each seat plays, for screen readers (the drawings are in Pieces.tsx). */
export const PIECE_NAME: Record<string, string> = { red: 'top hat', blue: 'racing car', yellow: 'sailing boat', green: 'terrier' }

export const MAX_ROUNDS = 100
export const JAIL = 10

/** The printed colour of each street group, in the order the server numbers them. */
export const GROUP_INK = ['#8a5a3b', '#8ec9e8', '#d9709f', '#e08a3c', '#c4413a', '#e5c542', '#3f9a5a', '#2f57a3']
export const GROUP_NAME = ['Brown', 'Light blue', 'Pink', 'Orange', 'Red', 'Yellow', 'Green', 'Dark blue']

export const BOARD: Square[] = [
  { name: 'Go', kind: 'go' },
  { name: 'Pointer Lane', kind: 'prop', group: 0, price: 60, house: 50, rent: [2, 10, 30, 90, 160, 250] },
  { name: 'Fortune', kind: 'fortune' },
  { name: 'Slice Street', kind: 'prop', group: 0, price: 60, house: 50, rent: [4, 20, 60, 180, 320, 450] },
  { name: 'Income Tax', kind: 'tax', tax: 200 },
  { name: 'Channel Station', kind: 'rail', price: 200 },
  { name: 'Mutex Mews', kind: 'prop', group: 1, price: 100, house: 50, rent: [6, 30, 90, 270, 400, 550] },
  { name: 'Fortune', kind: 'fortune' },
  { name: 'Select Square', kind: 'prop', group: 1, price: 100, house: 50, rent: [6, 30, 90, 270, 400, 550] },
  { name: 'Range Road', kind: 'prop', group: 1, price: 120, house: 50, rent: [8, 40, 100, 300, 450, 600] },
  { name: 'Jail', kind: 'jail' },
  { name: 'Gopher Gardens', kind: 'prop', group: 2, price: 140, house: 100, rent: [10, 50, 150, 450, 625, 750] },
  { name: 'Power Station', kind: 'util', price: 150 },
  { name: 'Buffer Boulevard', kind: 'prop', group: 2, price: 140, house: 100, rent: [10, 50, 150, 450, 625, 750] },
  { name: 'Worker Way', kind: 'prop', group: 2, price: 160, house: 100, rent: [12, 60, 180, 500, 700, 900] },
  { name: 'Goroutine Station', kind: 'rail', price: 200 },
  { name: 'Context Court', kind: 'prop', group: 3, price: 180, house: 100, rent: [14, 70, 200, 550, 750, 950] },
  { name: 'Fortune', kind: 'fortune' },
  { name: 'Deadline Drive', kind: 'prop', group: 3, price: 180, house: 100, rent: [14, 70, 200, 550, 750, 950] },
  { name: 'Timeout Terrace', kind: 'prop', group: 3, price: 200, house: 100, rent: [16, 80, 220, 600, 800, 1000] },
  { name: 'Free Parking', kind: 'parking' },
  { name: 'Closure Crescent', kind: 'prop', group: 4, price: 220, house: 150, rent: [18, 90, 250, 700, 875, 1050] },
  { name: 'Fortune', kind: 'fortune' },
  { name: 'Defer Drive', kind: 'prop', group: 4, price: 220, house: 150, rent: [18, 90, 250, 700, 875, 1050] },
  { name: 'Panic Place', kind: 'prop', group: 4, price: 240, house: 150, rent: [20, 100, 300, 750, 925, 1100] },
  { name: 'Runtime Railway', kind: 'rail', price: 200 },
  { name: 'Package Plaza', kind: 'prop', group: 5, price: 260, house: 150, rent: [22, 110, 330, 800, 975, 1150] },
  { name: 'Import Avenue', kind: 'prop', group: 5, price: 260, house: 150, rent: [22, 110, 330, 800, 975, 1150] },
  { name: 'Water Works', kind: 'util', price: 150 },
  { name: 'Export Way', kind: 'prop', group: 5, price: 280, house: 150, rent: [24, 120, 360, 850, 1025, 1200] },
  { name: 'Go to Jail', kind: 'gojail' },
  { name: 'Binary Boulevard', kind: 'prop', group: 6, price: 300, house: 200, rent: [26, 130, 390, 900, 1100, 1275] },
  { name: 'Linker Lane', kind: 'prop', group: 6, price: 300, house: 200, rent: [26, 130, 390, 900, 1100, 1275] },
  { name: 'Fortune', kind: 'fortune' },
  { name: 'Generics Grove', kind: 'prop', group: 6, price: 320, house: 200, rent: [28, 150, 450, 1000, 1200, 1400] },
  { name: 'Stdlib Station', kind: 'rail', price: 200 },
  { name: 'Fortune', kind: 'fortune' },
  { name: 'Main Street', kind: 'prop', group: 7, price: 350, house: 200, rent: [35, 175, 500, 1100, 1300, 1500] },
  { name: 'Luxury Tax', kind: 'tax', tax: 100 },
  { name: 'Gopher Heights', kind: 'prop', group: 7, price: 400, house: 200, rent: [50, 200, 600, 1400, 1700, 2000] },
]

export interface EstatesPosition {
  seats: Seat[]
  turn: number
  phase: 'roll' | 'land' | 'after' | 'auction'
  round: number
  cash: number[]
  pos: number[]
  jail: number[] // 0 free; 1 to 3 is the try the next roll will be
  out: boolean[] // bankrupt
  owner: number[] // per square: a seat index, or -1 for the bank
  houses: number[] // per square: 0 to 4 houses, 5 is a hotel
  mort: boolean[]
  doubles: number
  dice: [number, number]
  log: EstateEvent[] // the last 40 events, oldest first
  seq: number // seq of the newest event
  drawn: number // Fortune cards drawn so far
  deck: number[] | null // always null here: the server hides the order
  flow: FlowRow[] // per seat: money in and out by category
  worth: number[][] // per round, per seat: net worth at the start of the round
  jailcards: number[] // per seat: Get Out of Jail Free cards held
  auction: Auction | null // the property on the block
}

/** A property being sold to the highest bidder. `turn` is the bidder to act; bids are multiples of 10. */
export interface Auction { sq: number; bid: number; leader: number; turn: number; in: boolean[] }
export const BID_STEP = 10

/** Money in and out of one seat, indexed like FLOW_CATS (backend stats.go keeps the same order). */
export interface FlowRow { in: number[]; out: number[] }
export const FLOW_CATS = ['salary', 'rent', 'cards', 'sales', 'tax', 'property', 'buildings'] as const
export const FLOW_LABEL: Record<(typeof FLOW_CATS)[number], string> = {
  salary: 'Go salary', rent: 'Rent', cards: 'Fortune cards', sales: 'Houses sold, loans', tax: 'Taxes and fines', property: 'Properties bought', buildings: 'Houses, loans lifted',
}

/** Why a bid is not allowed, or null when it is: a whole number of tens from `low` up to the bidder's cash. */
export function bidProblem(draft: string, low: number, cash: number): string | null {
  const n = Number(draft)
  if (draft !== '' && Number.isInteger(n) && n % BID_STEP === 0 && n >= low && n <= cash) return null
  return `Bid a multiple of ${money(BID_STEP)} from ${money(low)} to ${money(cash)}.`
}

/** The vertical range of the net-worth chart: it fits the data (worths start near $1,500, so a zero baseline would squash every line), in steps of $250, at least $500 tall. */
export function chartRange(values: number[]): { lo: number; hi: number } {
  const lo = Math.max(0, Math.floor((Math.min(...values, 1500) - 100) / 250) * 250)
  const hi = Math.max(lo + 500, Math.ceil((Math.max(...values, 1500) + 100) / 250) * 250)
  return { lo, hi }
}

/** Moves labels that would overlap apart (top to bottom, at least `gap` between neighbours); the result is in the order of the input. */
export function spreadLabels(ys: number[], gap: number): number[] {
  const order = ys.map((_, i) => i).sort((a, b) => ys[a] - ys[b])
  const out = [...ys]
  order.forEach((i, k) => { if (k > 0 && out[i] - out[order[k - 1]] < gap) out[i] = out[order[k - 1]] + gap })
  return out
}

/** What a seat is worth: cash, properties at price (half if mortgaged) and houses at cost. Same sum as the server's netWorth. */
export function worthOf(p: Pick<EstatesPosition, 'cash' | 'owner' | 'houses' | 'mort'>, seat: number): number {
  let w = p.cash[seat]
  p.owner.forEach((o, sq) => {
    if (o !== seat) return
    w += p.mort[sq] ? Math.floor(BOARD[sq].price! / 2) : BOARD[sq].price!
    w += p.houses[sq] * (BOARD[sq].house ?? 0)
  })
  return w
}

/** One thing that happened. Mirrors backend events.go: integers are always present (0 is a real seat and square). */
export interface EstateEvent {
  seq: number
  kind: string
  p: number // the player it is about
  to: number // a seat, a square, or -1 for the bank, by kind
  sq: number
  amount: number
  why: string
  dice: [number, number]
}

export function parsePosition(pos: string): EstatesPosition {
  const p = JSON.parse(pos) as EstatesPosition
  p.log ??= [] // a game stored before the event log
  p.seq ??= 0
  p.flow ??= p.seats.map(() => ({ in: FLOW_CATS.map(() => 0), out: FLOW_CATS.map(() => 0) })) // a game stored before the books
  p.worth ??= []
  p.jailcards ??= p.seats.map(() => 0)
  p.auction ??= null
  return p
}

/** Where a square sits on the 11 by 11 grid of the board (1-based rows and columns). Square 0 is Go, bottom right. */
export function cellOf(sq: number): { row: number; col: number; side: 'b' | 'l' | 't' | 'r' | 'corner' } {
  if (sq === 0) return { row: 11, col: 11, side: 'corner' }
  if (sq < 10) return { row: 11, col: 11 - sq, side: 'b' }
  if (sq === 10) return { row: 11, col: 1, side: 'corner' }
  if (sq < 20) return { row: 21 - sq, col: 1, side: 'l' }
  if (sq === 20) return { row: 1, col: 1, side: 'corner' }
  if (sq < 30) return { row: 1, col: sq - 19, side: 't' }
  if (sq === 30) return { row: 1, col: 11, side: 'corner' }
  return { row: sq - 29, col: 11, side: 'r' }
}

/** Corners are wider than the squares between them, as on the printed board. */
export const CORNER = 1.55
const TRACKS = [CORNER, 1, 1, 1, 1, 1, 1, 1, 1, 1, CORNER]
const TOTAL = TRACKS.reduce((a, b) => a + b, 0)
/** The middle of a grid track (1-based) as a share of the board's width or height. */
export const centre = (track: number) => (TRACKS.slice(0, track - 1).reduce((a, b) => a + b, 0) + TRACKS[track - 1] / 2) / TOTAL
/**
 * Where a pawn stands on a square, as shares of the board's width and height: on the strip that faces
 * the middle of the board (where the colour band is), so it does not hide the name. Corners use their middle.
 */
export function anchor(sq: number): { x: number; y: number; side: 'b' | 'l' | 't' | 'r' | 'corner' } {
  const c = cellOf(sq)
  let x = centre(c.col)
  let y = centre(c.row)
  const lift = 0.38 * (CORNER / TOTAL) // from the middle of the cell toward its inner edge
  if (c.side === 'b') y -= lift
  else if (c.side === 't') y += lift
  else if (c.side === 'l') x += lift
  else if (c.side === 'r') x -= lift
  else y += 0.3 * (CORNER / TOTAL) // a corner's words sit at the top: stand low
  return { x, y, side: c.side }
}

export const GRID = TRACKS.map((t) => `${t}fr`).join(' ')

/** What lifting a mortgage costs: the loan plus a tenth, rounded up (integer maths, as on the server: 50 * 1.1 is not exactly 55 in floating point). */
export const liftCost = (sq: number) => Math.floor(((BOARD[sq].price! / 2) * 11 + 9) / 10)

export const money = (n: number) => `$${n.toLocaleString('en-US')}`

/** What the player standing on a square would owe today (the squares of one colour set count the owner's set). */
export function rentNow(p: EstatesPosition, sq: number): number {
  const s = BOARD[sq]
  const o = p.owner[sq]
  if (o < 0 || p.mort[sq]) return 0
  if (s.kind === 'prop') {
    if (p.houses[sq] > 0) return s.rent![p.houses[sq]]
    const set = BOARD.flatMap((b, i) => (b.kind === 'prop' && b.group === s.group ? [i] : []))
    return set.every((i) => p.owner[i] === o) ? 2 * s.rent![0] : s.rent![0]
  }
  if (s.kind === 'rail') return 25 << (BOARD.reduce((n, b, i) => n + (b.kind === 'rail' && p.owner[i] === o ? 1 : 0), 0) - 1)
  if (s.kind === 'util') {
    const both = BOARD.reduce((n, b, i) => n + (b.kind === 'util' && p.owner[i] === o ? 1 : 0), 0) === 2
    return (both ? 10 : 4) * (p.dice[0] + p.dice[1])
  }
  return 0
}
