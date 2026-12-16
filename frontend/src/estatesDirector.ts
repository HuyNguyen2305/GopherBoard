import { BOARD, money, type Auction, type EstateEvent, type EstatesPosition, type FlowRow } from './estates.ts'

/** What the table shows right now. The director moves it forward one event at a time. */
export interface Presented {
  pos: number[]
  cash: number[]
  owner: number[]
  houses: number[]
  mort: boolean[]
  jail: number[]
  out: boolean[]
  turn: number
  dice: [number, number]
  flow: FlowRow[]
  jailcards: number[]
  auction: Auction | null
}

export const presentedOf = (p: EstatesPosition): Presented => ({
  pos: [...p.pos], cash: [...p.cash], owner: [...p.owner], houses: [...p.houses], mort: [...p.mort],
  jail: [...p.jail], out: [...p.out], turn: p.turn, dice: [...p.dice], flow: p.flow.map((f) => ({ in: [...f.in], out: [...f.out] })), jailcards: [...(p.jailcards ?? p.seats.map(() => 0))],
  auction: p.auction ? { ...p.auction, in: [...p.auction.in] } : null,
})

/** One event applied to what is shown. Pure; mirrors `replay` in the Go tests, which proves it matches the engine. */
export function applyEvent(s: Presented, e: EstateEvent): Presented {
  const n: Presented = { ...s, pos: [...s.pos], cash: [...s.cash], owner: [...s.owner], houses: [...s.houses], mort: [...s.mort], jail: [...s.jail], out: [...s.out], flow: s.flow.map((f) => ({ in: [...f.in], out: [...f.out] })), jailcards: [...s.jailcards], auction: s.auction ? { ...s.auction, in: [...s.auction.in] } : null }
  const book = (seat: number, side: 'in' | 'out', cat: number) => { n.flow[seat][side][cat] += e.amount } // mirrors backend stats.go track
  switch (e.kind) {
    case 'roll': n.dice = [...e.dice]; break
    case 'move': n.pos[e.p] = e.to; break
    case 'collect': n.cash[e.p] += e.amount; book(e.p, 'in', e.why === 'passing Go' ? 0 : 2); break
    case 'pay': {
      n.cash[e.p] -= e.amount
      if (e.to >= 0) n.cash[e.to] += e.amount
      const cat = e.why.startsWith('rent') ? 1 : e.why.startsWith('Fortune') ? 2 : 4
      book(e.p, 'out', cat)
      if (e.to >= 0) book(e.to, 'in', cat)
      break
    }
    case 'buy': n.owner[e.sq] = e.p; n.cash[e.p] -= e.amount; book(e.p, 'out', 5); break
    case 'build': n.houses[e.sq]++; n.cash[e.p] -= e.amount; book(e.p, 'out', 6); break
    case 'sell': n.houses[e.sq]--; n.cash[e.p] += e.amount; book(e.p, 'in', 3); break
    case 'mortgage': n.mort[e.sq] = true; n.cash[e.p] += e.amount; book(e.p, 'in', 3); break
    case 'unmortgage': n.mort[e.sq] = false; n.cash[e.p] -= e.amount; book(e.p, 'out', 6); break
    case 'jail': n.pos[e.p] = 10; n.jail[e.p] = 1; break
    case 'jailtry': n.jail[e.p]++; break
    case 'free': n.jail[e.p] = 0; if (e.why === 'card') n.jailcards[e.p]--; break
    case 'keepcard': n.jailcards[e.p]++; break
    case 'auction': n.auction = { sq: e.sq, bid: 0, leader: -1, turn: e.p, in: n.out.map((o) => !o) }; break
    case 'bidder': if (n.auction) n.auction.turn = e.p; break
    case 'bid': if (n.auction) { n.auction.bid = e.amount; n.auction.leader = e.p } break
    case 'fold': if (n.auction) n.auction.in[e.p] = false; break
    case 'auctionend': n.auction = null; break
    case 'bankrupt':
      n.out[e.p] = true
      n.jailcards[e.p] = 0
      n.owner.forEach((o, sq) => {
        if (o !== e.p) return
        n.houses[sq] = 0
        if (e.to >= 0) n.owner[sq] = e.to
        else { n.owner[sq] = -1; n.mort[sq] = false }
      })
      break
    case 'turn': n.turn = e.p; break
  }
  return n
}

/** How long an event holds the table, so each can be seen. Reduced motion keeps the order but hurries it. */
export function beatMs(e: EstateEvent, reduced: boolean): number {
  const ms = (() => {
    switch (e.kind) {
      case 'roll': return 1400
      case 'move': return 180 * Math.max(1, (e.to - e.sq + 40) % 40) + 320
      case 'card': return 2200
      case 'jail': return 800
      case 'auction': case 'bid': return 900
      case 'bidder': return 350
      case 'fold': return 650
      case 'auctionend': return 600
      case 'bankrupt': return 1400
      case 'win': return 1600
      case 'turn': return 500
      case 'jailtry': case 'free': case 'keepcard': return 600
      default: return 1000 // money and property
    }
  })()
  return reduced ? Math.round(ms * 0.4) : ms
}

/**
 * What to do with a position that arrived, given the newest event already queued or shown:
 * nothing (same seq), play the events it adds, or show it as it is (events were lost: a long
 * absence or a restart, so the log no longer joins up with what was seen).
 */
export function planUpdate(seen: number, p: Pick<EstatesPosition, 'seq' | 'log'>): { kind: 'same' } | { kind: 'snap' } | { kind: 'play'; events: EstateEvent[] } {
  if (p.seq === seen) return { kind: 'same' }
  const events = p.log.filter((e) => e.seq > seen)
  return events.length > 0 && events[0].seq === seen + 1 ? { kind: 'play', events } : { kind: 'snap' }
}

/** One line of the ledger: what happened, who gained or lost, and what everyone holds afterwards. */
export interface LedgerLine {
  seq: number
  p: number
  text: string
  delta: Record<number, number>
  balance: number[]
}

/** An event in words, or null when it deserves no line (the turn passing). `who` turns a seat into a name. */
export function describeEvent(e: EstateEvent, who: (seat: number) => string): string | null {
  const me = who(e.p)
  const at = BOARD[e.sq]?.name
  switch (e.kind) {
    case 'roll': return `${me} rolled ${e.dice[0]} and ${e.dice[1]}${e.dice[0] === e.dice[1] ? ' — doubles' : ''}`
    case 'move': return `${me} landed on ${BOARD[e.to].name}`
    case 'collect': return `${me} collected ${money(e.amount)} (${e.why})`
    case 'pay': return `${me} paid ${e.to >= 0 ? who(e.to) : 'the bank'} ${money(e.amount)} (${e.why})`
    case 'buy': return e.why === 'auction' ? `${me} won ${at} at auction for ${money(e.amount)}` : `${me} bought ${at} for ${money(e.amount)}`
    case 'auction': return `${at} goes to auction`
    case 'bid': return `${me} bid ${money(e.amount)}`
    case 'fold': return e.why ? `${me} cannot raise and drops out` : `${me} folded`
    case 'build': return `${me} built on ${at} for ${money(e.amount)}`
    case 'sell': return `${me} sold a house on ${at} for ${money(e.amount)}`
    case 'mortgage': return `${me} mortgaged ${at} for ${money(e.amount)}`
    case 'unmortgage': return `${me} lifted the mortgage on ${at} for ${money(e.amount)}`
    case 'card': return `${me} drew: ${e.why}`
    case 'jail': return `${me} went to jail`
    case 'jailtry': return `${me} stayed in jail`
    case 'free': return e.why === 'card' ? `${me} used a Get Out of Jail Free card` : `${me} is out of jail`
    case 'keepcard': return `${me} keeps the card for later`
    case 'bankrupt': return `${me} is bankrupt; everything goes to ${e.to >= 0 ? who(e.to) : 'the bank'}`
    case 'win': return e.p >= 0 ? `${who(e.p)} won the game` : 'The game ended in a tie'
    default: return null
  }
}
