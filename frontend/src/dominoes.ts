/** The four colours at a dominoes table (kept here so the node tests need nothing from the browser code). */
export type Seat = 'red' | 'blue' | 'yellow' | 'green'

// Mirrors backend/internal/engine/dominoes: same position string, same moves.
export const DOMINO_SEATS: Seat[] = ['red', 'blue', 'yellow', 'green']
/** Each seat's colour, used on the tile backs and the seat list. */
export const SEAT_HUE: Record<string, string> = { red: '#b8483c', blue: '#4a78b4', yellow: '#cf9f2a', green: '#468f5c' }

export interface Tile {
  a: number
  b: number
}
/** A hand is either the tiles themselves (yours) or just how many there are (everyone else's). */
export type Hand = { tiles: Tile[] } | { count: number }

export interface DominoPosition {
  colors: Seat[]
  turn: Seat
  line: Tile[] // as placed, left to right
  hands: Hand[] // indexed like colors
  yard: number // tiles left in the boneyard
  passes: number
}

const tiles = (s: string): Tile[] => (s === '-' ? [] : s.split(' ').map((t) => ({ a: +t[0], b: +t[1] })))

/** Reads a position as the server sends it to this browser (other hands are "#n"). */
export function parsePosition(pos: string): DominoPosition {
  const f = pos.split(';')
  const colors = f[1].split(',') as Seat[]
  return {
    colors,
    turn: colors[+f[2]],
    line: tiles(f[3]),
    hands: f[4].split('/').map((h) => (h.startsWith('#') ? { count: +h.slice(1) } : { tiles: tiles(h) })),
    yard: +f[5].slice(1),
    passes: +f[6],
  }
}

export const handSize = (h: Hand) => ('tiles' in h ? h.tiles.length : h.count)
export const nameOf = (t: Tile) => `${t.a}-${t.b}`

/** Which ends of the line each tile of your hand can go on, from the server's legal moves. */
export function playable(legal: string[]) {
  const sides = new Map<string, Set<'L' | 'R'>>()
  for (const m of legal) {
    const [name, side] = m.split('@')
    if (side) sides.set(name, (sides.get(name) ?? new Set()).add(side as 'L' | 'R'))
  }
  return sides
}

// ---- the snaking line -------------------------------------------------------
// The line is drawn as rows of COLS tiles that snake: row 0 runs left to right,
// row 1 right to left, row -1 (above, for tiles played on the left end) right to
// left, and so on. A tile keeps its cell for the whole game, so nothing jumps
// when the line grows, because its cell comes from how many tiles went on the
// left end, not from its place in the list.
export const COLS = 7
const MID = Math.floor(COLS / 2) // the first tile sits in the middle of row 0

/** How many tiles were put on the left end after the first one. */
export function leftPlays(moves: { move: string }[]) {
  const plays = moves.filter((m) => m.move.includes('@'))
  return Math.max(0, plays.filter((m) => m.move.endsWith('@L')).length - 1)
}

export interface Cell {
  row: number
  col: number // 1-based grid column, already mirrored on right-to-left rows
  flip: boolean // the row runs right to left, so the tile is turned round
}

/** Cell of the tile whose place along the line is `p` (0 is the first tile played). */
export function cellAt(p: number): Cell {
  const q = p + MID
  const row = Math.floor(q / COLS)
  const at = q - row * COLS // 0..COLS-1 along the row
  const flip = Math.abs(row) % 2 === 1
  return { row, col: (flip ? COLS - 1 - at : at) + 1, flip }
}
