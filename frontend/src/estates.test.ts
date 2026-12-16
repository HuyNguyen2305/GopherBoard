import assert from 'node:assert/strict'
import { test } from 'node:test'
import { anchor, BOARD, cellOf, centre, liftCost, rentNow, worthOf, type EstatesPosition } from './estates.ts'

const base = (): EstatesPosition => ({
  seats: ['red', 'blue'], turn: 0, phase: 'roll', round: 1, cash: [1500, 1500], pos: [0, 0], jail: [0, 0], out: [false, false],
  owner: Array(40).fill(-1), houses: Array(40).fill(0), mort: Array(40).fill(false), doubles: 0, dice: [0, 0], log: [], seq: 0, drawn: 0, deck: null, flow: [], worth: [], jailcards: [], auction: null,
})

test('the squares run round the board edge: every neighbour is one cell away, corners are where they should be', () => {
  for (let sq = 0; sq < 40; sq++) {
    const a = cellOf(sq)
    const b = cellOf((sq + 1) % 40)
    assert.equal(Math.abs(a.row - b.row) + Math.abs(a.col - b.col), 1, `squares ${sq} and ${sq + 1}`)
  }
  assert.deepEqual([0, 10, 20, 30].map((s) => cellOf(s).side), ['corner', 'corner', 'corner', 'corner'])
  assert.equal(new Set(BOARD.map((_, i) => `${cellOf(i).row},${cellOf(i).col}`)).size, 40)
})

test('a pawn stands on the strip facing the middle of the board, and low in a corner', () => {
  const mid = (sq: number) => ({ x: centre(cellOf(sq).col), y: centre(cellOf(sq).row) })
  assert.ok(anchor(3).y < mid(3).y, 'bottom row: above the middle of the cell')
  assert.ok(anchor(23).y > mid(23).y, 'top row: below it')
  assert.ok(anchor(13).x > mid(13).x, 'left column: to the right of it')
  assert.ok(anchor(33).x < mid(33).x, 'right column: to the left of it')
  assert.equal(anchor(3).x, mid(3).x)
  assert.ok(anchor(0).y > mid(0).y, 'a corner: low')
})

test('the board is 40 squares and the track centres sit symmetrically', () => {
  assert.equal(BOARD.length, 40)
  assert.ok(Math.abs(centre(1) + centre(11) - 1) < 1e-9)
  assert.ok(Math.abs(centre(6) - 0.5) < 1e-9)
})

test('rent follows the same rules as the server', () => {
  const p = base()
  p.owner[1] = 1
  assert.equal(rentNow(p, 1), 2)
  p.owner[3] = 1 // the whole brown set
  assert.equal(rentNow(p, 1), 4)
  p.houses[1] = 2
  assert.equal(rentNow(p, 1), 30)
  p.mort[1] = true
  assert.equal(rentNow(p, 1), 0)
  p.owner[5] = 1
  p.owner[15] = 1
  assert.equal(rentNow(p, 5), 50)
  p.owner[12] = 1
  p.dice = [3, 4]
  assert.equal(rentNow(p, 12), 28)
})

test('lifting a mortgage costs the loan plus a tenth, rounded up, as on the server', () => {
  assert.equal(liftCost(1), 33)
  assert.equal(liftCost(5), 110) // a station: 100 plus 10
  assert.equal(liftCost(12), 83) // a utility: 75 plus 7.5, rounded up
})

test('net worth counts cash, properties (half when mortgaged) and houses at cost, as the server does', () => {
  const p = base()
  p.owner[1] = 0; p.owner[3] = 0; p.houses[1] = 2; p.mort[3] = true
  assert.equal(worthOf(p, 0), 1500 + 60 + 2 * 50 + 30)
  assert.equal(worthOf(p, 1), 1500)
})
