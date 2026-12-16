import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import type { EstateEvent } from './estates.ts'
import { applyEvent, beatMs, describeEvent, planUpdate, presentedOf, type Presented } from './estatesDirector.ts'

const start = (): Presented => ({
  pos: [0, 0], cash: [1500, 1500], owner: Array(40).fill(-1), houses: Array(40).fill(0), mort: Array(40).fill(false),
  jail: [0, 0], out: [false, false], turn: 0, dice: [0, 0],
  flow: [0, 1].map(() => ({ in: Array(7).fill(0), out: Array(7).fill(0) })), jailcards: [0, 0], auction: null,
})
const ev = (e: Partial<EstateEvent>): EstateEvent => ({ seq: 1, kind: 'turn', p: 0, to: 0, sq: 0, amount: 0, card: 0, why: '', dice: [0, 0], ...e })
const who = (i: number) => ['Red', 'Blue'][i]

test('money moves to a player or to the bank', () => {
  let s = applyEvent(start(), ev({ kind: 'pay', p: 0, to: 1, amount: 4 }))
  assert.deepEqual(s.cash, [1496, 1504])
  s = applyEvent(s, ev({ kind: 'pay', p: 1, to: -1, amount: 200 }))
  assert.deepEqual(s.cash, [1496, 1304])
  s = applyEvent(s, ev({ kind: 'collect', p: 0, amount: 200 }))
  assert.equal(s.cash[0], 1696)
})

test('buying, building, selling and mortgaging change the square and the cash', () => {
  let s = applyEvent(start(), ev({ kind: 'buy', p: 1, sq: 3, amount: 60 }))
  assert.equal(s.owner[3], 1)
  s = applyEvent(s, ev({ kind: 'build', p: 1, sq: 3, amount: 50 }))
  assert.equal(s.houses[3], 1)
  s = applyEvent(s, ev({ kind: 'sell', p: 1, sq: 3, amount: 25 }))
  s = applyEvent(s, ev({ kind: 'mortgage', p: 1, sq: 3, amount: 30 }))
  assert.deepEqual([s.houses[3], s.mort[3], s.cash[1]], [0, true, 1500 - 60 - 50 + 25 + 30])
  s = applyEvent(s, ev({ kind: 'unmortgage', p: 1, sq: 3, amount: 33 }))
  assert.equal(s.mort[3], false)
})

test('moving, jail and the turn', () => {
  let s = applyEvent(start(), ev({ kind: 'move', p: 0, sq: 0, to: 7 }))
  assert.equal(s.pos[0], 7)
  s = applyEvent(s, ev({ kind: 'jail', p: 0 }))
  assert.deepEqual([s.pos[0], s.jail[0]], [10, 1])
  s = applyEvent(s, ev({ kind: 'jailtry', p: 0 }))
  assert.equal(s.jail[0], 2)
  s = applyEvent(s, ev({ kind: 'free', p: 0 }))
  s = applyEvent(s, ev({ kind: 'turn', p: 1 }))
  assert.deepEqual([s.jail[0], s.turn], [0, 1])
})

test('bankruptcy hands everything to a player, or back to the bank with the mortgages cleared', () => {
  let s = start()
  s.owner[1] = 0; s.owner[3] = 0; s.houses[3] = 2; s.mort[1] = true
  const toPlayer = applyEvent(s, ev({ kind: 'bankrupt', p: 0, to: 1 }))
  assert.deepEqual([toPlayer.owner[1], toPlayer.owner[3], toPlayer.houses[3], toPlayer.mort[1], toPlayer.out[0]], [1, 1, 0, true, true])
  const toBank = applyEvent(s, ev({ kind: 'bankrupt', p: 0, to: -1 }))
  assert.deepEqual([toBank.owner[1], toBank.mort[1]], [-1, false])
  assert.equal(s.owner[1], 0, 'the old state is not changed')
})

test('events from the Go engine, replayed, give the server position after every move', () => {
  const fx = JSON.parse(readFileSync(new URL('./estates.fixture.json', import.meta.url), 'utf8'))
  let s: Presented = presentedOf(fx.start)
  const kinds = new Set<string>()
  fx.steps.forEach((step: { events: EstateEvent[]; after: Presented }, i: number) => {
    for (const e of step.events ?? []) { // a move that changes nothing (a pass) records null
      s = applyEvent(s, e)
      kinds.add(e.kind)
    }
    assert.deepEqual(s, presentedOf(step.after as never), `after move ${i}`)
  })
  for (const k of ['roll', 'move', 'pay', 'buy', 'card', 'jail']) assert.ok(kinds.has(k), `the recorded game should include ${k}`)
})

test('a longer event holds the table longer, and reduced motion hurries without reordering', () => {
  assert.ok(beatMs(ev({ kind: 'card' }), false) > beatMs(ev({ kind: 'pay' }), false))
  assert.ok(beatMs(ev({ kind: 'move', sq: 0, to: 10 }), false) > beatMs(ev({ kind: 'move', sq: 0, to: 2 }), false))
  assert.ok(beatMs(ev({ kind: 'move', sq: 38, to: 2 }), false) < beatMs(ev({ kind: 'move', sq: 0, to: 10 }), false), 'a move over Go is 4 squares, not 36')
  assert.ok(beatMs(ev({ kind: 'roll' }), true) < beatMs(ev({ kind: 'roll' }), false))
})

test('events are told in words for the ledger', () => {
  assert.equal(describeEvent(ev({ kind: 'pay', p: 0, to: 1, amount: 4, why: 'rent, Slice Street' }), who), 'Red paid Blue $4 (rent, Slice Street)')
  assert.equal(describeEvent(ev({ kind: 'pay', p: 1, to: -1, amount: 200, why: 'Income Tax' }), who), 'Blue paid the bank $200 (Income Tax)')
  assert.equal(describeEvent(ev({ kind: 'roll', p: 0, dice: [3, 3] }), who), 'Red rolled 3 and 3 — doubles')
  assert.equal(describeEvent(ev({ kind: 'card', p: 1, card: 8, why: 'Advance to Go. Collect $200.' }), who), 'Blue drew: Advance to Go. Collect $200.')
  assert.equal(describeEvent(ev({ kind: 'bankrupt', p: 0, to: 1 }), who), 'Red is bankrupt; everything goes to Blue')
  assert.equal(describeEvent(ev({ kind: 'win', p: -1 }), who), 'The game ended in a tie')
  assert.equal(describeEvent(ev({ kind: 'turn', p: 1 }), who), null)
})

test('an update plays only the events not seen yet, in order, however many arrive together', () => {
  const log = [3, 4, 5, 6].map((seq) => ev({ seq }))
  assert.deepEqual(planUpdate(2, { seq: 6, log }), { kind: 'play', events: log })
  assert.deepEqual(planUpdate(4, { seq: 6, log }), { kind: 'play', events: log.slice(2) })
})

test('a page opened mid-game or a position with nothing new plays nothing', () => {
  const log = [3, 4].map((seq) => ev({ seq }))
  assert.deepEqual(planUpdate(4, { seq: 4, log }), { kind: 'same' }) // a reload starts "seen" at the server seq
  assert.deepEqual(planUpdate(0, { seq: 0, log: [] }), { kind: 'same' })
})

test('when the log no longer joins up with what was seen, the table is shown as the server has it', () => {
  const log = [10, 11].map((seq) => ev({ seq }))
  assert.deepEqual(planUpdate(3, { seq: 11, log }), { kind: 'snap' }) // 4..9 fell off the log
  assert.deepEqual(planUpdate(9, { seq: 9, log: [] }) , { kind: 'same' })
  assert.deepEqual(planUpdate(5, { seq: 7, log: [] }), { kind: 'snap' }) // a position that lost its log
})

test('a Get Out of Jail Free card is kept, spent to leave jail, and handed back on bankruptcy', () => {
  let s = applyEvent(start(), ev({ kind: 'keepcard', p: 0 }))
  assert.deepEqual(s.jailcards, [1, 0])
  s = applyEvent(applyEvent(s, ev({ kind: 'jail', p: 0 })), ev({ kind: 'free', p: 0, why: 'card' }))
  assert.deepEqual([s.jail[0], s.jailcards[0]], [0, 0])
  const kept = applyEvent(start(), ev({ kind: 'keepcard', p: 1 }))
  assert.deepEqual(applyEvent(kept, ev({ kind: 'bankrupt', p: 1, to: 0 })).jailcards, [0, 0])
  assert.equal(describeEvent(ev({ kind: 'free', p: 0, why: 'card' }), who), 'Red used a Get Out of Jail Free card')
  assert.equal(describeEvent(ev({ kind: 'free', p: 0 }), who), 'Red is out of jail')
})

test('an auction opens, takes bids and folds, and closes; the winner pays through the buy event', () => {
  let s = applyEvent(start(), ev({ kind: 'auction', p: 0, sq: 3 }))
  assert.deepEqual(s.auction, { sq: 3, bid: 0, leader: -1, turn: 0, in: [true, true] })
  s = applyEvent(s, ev({ kind: 'bidder', p: 1 }))
  s = applyEvent(s, ev({ kind: 'bid', p: 1, amount: 40 }))
  assert.deepEqual([s.auction!.bid, s.auction!.leader, s.auction!.turn], [40, 1, 1])
  s = applyEvent(s, ev({ kind: 'fold', p: 0 }))
  assert.deepEqual(s.auction!.in, [false, true])
  s = applyEvent(applyEvent(s, ev({ kind: 'auctionend', sq: 3 })), ev({ kind: 'buy', p: 1, sq: 3, amount: 40, why: 'auction' }))
  assert.deepEqual([s.auction, s.owner[3], s.cash[1]], [null, 1, 1460])
  assert.equal(describeEvent(ev({ kind: 'buy', p: 1, sq: 3, amount: 40, why: 'auction' }), who), 'Blue won Slice Street at auction for $40')
  assert.equal(describeEvent(ev({ kind: 'bid', p: 0, amount: 30 }), who), 'Red bid $30')
  assert.equal(describeEvent(ev({ kind: 'fold', p: 0, why: 'cannot raise' }), who), 'Red cannot raise and drops out')
  assert.equal(describeEvent(ev({ kind: 'auction', p: 0, sq: 3 }), who), 'Slice Street goes to auction')
})
