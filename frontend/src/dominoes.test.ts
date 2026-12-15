import assert from 'node:assert/strict'
import { test } from 'node:test'
import { cellAt, COLS, leftPlays, parsePosition, playable } from './dominoes.ts'

test('the line snakes: each tile touches the one before it, on either side of the first tile', () => {
  const first = cellAt(0)
  assert.deepEqual([first.row, first.col], [0, Math.floor(COLS / 2) + 1])
  for (let p = -40; p < 40; p++) {
    const a = cellAt(p)
    const b = cellAt(p + 1)
    const next = a.row === b.row ? Math.abs(a.col - b.col) === 1 : a.col === b.col && Math.abs(a.row - b.row) === 1
    assert.ok(next, `tile ${p} and ${p + 1} are not neighbours`)
  }
})

test('a tile keeps its cell when the line grows on the left', () => {
  // the first tile is p = 0 however many tiles are later put on the left end
  assert.equal(leftPlays([{ move: '3-3@L' }, { move: '3-5@R' }]), 0)
  assert.equal(leftPlays([{ move: '3-3@L' }, { move: 'draw' }, { move: '1-3@L' }, { move: '0-1@L' }]), 2)
  assert.equal(leftPlays([{ move: 'draw' }]), 0)
})

test('a position with other hands hidden reads as counts, and your own as tiles', () => {
  const p = parsePosition('dom1;red,blue;1;33 35;05 12/#6;#14;0')
  assert.equal(p.turn, 'blue')
  assert.deepEqual(p.line, [{ a: 3, b: 3 }, { a: 3, b: 5 }])
  assert.deepEqual(p.hands[0], { tiles: [{ a: 0, b: 5 }, { a: 1, b: 2 }] })
  assert.deepEqual(p.hands[1], { count: 6 })
  assert.equal(p.yard, 14)
  assert.deepEqual(parsePosition('dom1;red,blue;0;-;#0/#7;#0;2').hands.map((h) => ('count' in h ? h.count : -1)), [0, 7])
})

test('legal moves group by tile, with the ends each one fits', () => {
  const s = playable(['3-5@L', '3-5@R', '1-3@L', 'draw'])
  assert.deepEqual([...(s.get('3-5') ?? [])].sort(), ['L', 'R'])
  assert.deepEqual([...(s.get('1-3') ?? [])], ['L'])
  assert.equal(s.has('draw'), false)
})
