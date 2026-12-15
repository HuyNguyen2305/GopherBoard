import assert from 'node:assert/strict'
import { test } from 'node:test'
import { boardSummary, landingRow, parsePosition, topDisc, winningLine } from './connect4.ts'

const empty = '.'.repeat(42)
const put = (grid: string, row: number, col: number, ch: string) => grid.slice(0, row * 7 + col) + ch + grid.slice(row * 7 + col + 1)

test('a position reads top row first, with the side to move', () => {
  const p = parsePosition('b:' + put(put(empty, 5, 3, 'w'), 4, 3, 'b'))
  assert.equal(p.turn, 'black')
  assert.equal(p.rows[5][3], 'w')
  assert.equal(p.rows[4][3], 'b')
})

test('a disc lands on the lowest free row, and a full column takes none', () => {
  let g = empty
  assert.equal(landingRow(parsePosition('w:' + g).rows, 2), 5)
  g = put(put(g, 5, 2, 'w'), 4, 2, 'b')
  const rows = parsePosition('w:' + g).rows
  assert.equal(landingRow(rows, 2), 3)
  assert.equal(topDisc(rows, 2), 4) // the black disc was played last there
  assert.equal(topDisc(rows, 0), -1)
  for (let r = 0; r < 6; r++) g = put(g, r, 6, r % 2 ? 'w' : 'b')
  assert.equal(landingRow(parsePosition('w:' + g).rows, 6), -1)
})

test('finds a line of four in each direction, and none for three', () => {
  const line = (cells: [number, number][]) => cells.reduce((g, [r, c]) => put(g, r, c, 'w'), empty)
  const find = (cells: [number, number][]) => winningLine(parsePosition('w:' + line(cells)).rows)?.length
  assert.equal(find([[5, 0], [5, 1], [5, 2], [5, 3]]), 4) // across
  assert.equal(find([[5, 4], [4, 4], [3, 4], [2, 4]]), 4) // up
  assert.equal(find([[5, 0], [4, 1], [3, 2], [2, 3]]), 4) // up and right
  assert.equal(find([[5, 6], [4, 5], [3, 4], [2, 3]]), 4) // up and left
  assert.equal(find([[5, 0], [5, 1], [5, 2]]), undefined)
})

test('the board reads aloud column by column, bottom first', () => {
  const g = put(put(put(empty, 5, 3, 'w'), 4, 3, 'b'), 5, 0, 'b')
  const said = boardSummary(parsePosition('w:' + g).rows)
  assert.match(said, /Column 1: Yellow\./)
  assert.match(said, /Column 4: Red, Yellow\./)
  assert.match(said, /Column 7: empty\./)
})
