// Mirrors backend/internal/engine/connect4: "<w|b>:<42 chars>", top row first, left to right.
export const COLS = 7
export const ROWS = 6
export type Side = 'white' | 'black'
export type Cell = '.' | 'w' | 'b'

/** The two sides are called Red (moves first) and Yellow here; the server's names are white and black. */
export const SIDE_NAME: Record<string, string> = { white: 'Red', black: 'Yellow' }

export interface Connect4Position {
  turn: Side
  rows: Cell[][] // rows[0] is the top row
}

export function parsePosition(pos: string): Connect4Position {
  const [side, grid] = pos.split(':')
  const rows = Array.from({ length: ROWS }, (_, r) => [...grid.slice(r * COLS, (r + 1) * COLS)] as Cell[])
  return { turn: side === 'w' ? 'white' : 'black', rows }
}

/** The row a disc dropped in `col` would land on (0 is the top), or -1 when the column is full. */
export function landingRow(rows: Cell[][], col: number) {
  for (let r = ROWS - 1; r >= 0; r--) if (rows[r][col] === '.') return r
  return -1
}

/** The row of the top disc in a column, or -1 if it is empty: that is the one played last there. */
export function topDisc(rows: Cell[][], col: number) {
  const r = landingRow(rows, col)
  return r === ROWS - 1 ? -1 : r + 1
}

/** The four cells of a winning line as [row, col] pairs, or null. */
export function winningLine(rows: Cell[][]): [number, number][] | null {
  for (let r = 0; r < ROWS; r++) {
    for (let c = 0; c < COLS; c++) {
      const p = rows[r][c]
      if (p === '.') continue
      for (const [dr, dc] of [[0, 1], [1, 0], [1, 1], [1, -1]]) {
        const line: [number, number][] = [[r, c]]
        for (let i = 1; i < 4; i++) {
          const rr = r + i * dr
          const cc = c + i * dc
          if (rr < 0 || rr >= ROWS || cc < 0 || cc >= COLS || rows[rr][cc] !== p) break
          line.push([rr, cc])
        }
        if (line.length === 4) return line
      }
    }
  }
  return null
}

/** The board in words for a screen reader: each column from the bottom up, e.g. "Column 4: Red, Yellow". */
export function boardSummary(rows: Cell[][]) {
  const cols = Array.from({ length: COLS }, (_, c) => {
    const discs: string[] = []
    for (let r = ROWS - 1; r >= 0; r--) if (rows[r][c] !== '.') discs.push(rows[r][c] === 'w' ? 'Red' : 'Yellow')
    return `Column ${c + 1}: ${discs.length ? discs.join(', ') : 'empty'}`
  })
  return `Connect Four board. ${cols.join('. ')}.`
}
