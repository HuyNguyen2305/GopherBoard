import type { Seat as Color } from './api'

// Mirrors backend/internal/engine/parcheesi: same position string, same squares.
export const SEATS: Color[] = ['red', 'blue', 'yellow', 'green']
const LETTERS = 'rbyg'
const ARM = 17
const RING = 68
const HOME = 71
export const NEST = -1

export interface ParcheesiPosition {
  colors: Color[] // who plays, in turn order
  turn: Color
  pawns: Record<string, number[]> // colour -> progress of each of its four pawns
  pending: number[] // dice and bonuses still to play
  roll: number[]
  rng: string // changes with every roll of the dice
}

export function parsePosition(pos: string): ParcheesiPosition {
  const f = pos.split('|')
  const colors = [...f[1]].map((l) => SEATS[LETTERS.indexOf(l)])
  const pawns: Record<string, number[]> = {}
  f[2].split(';').forEach((g, i) => (pawns[colors[i]] = g.split(',').map(Number)))
  const nums = (s: string) => (s ? s.split(',').map(Number) : [])
  return { colors, turn: SEATS[LETTERS.indexOf(f[0])], pawns, pending: nums(f[3]), roll: nums(f[4]), rng: f[7] }
}

export const homeCount = (p: ParcheesiPosition, c: Color) => p.pawns[c].filter((x) => x === HOME).length

// ---- board geometry --------------------------------------------------------
// A 19 x 19 grid. Each arm is three squares wide and eight long: two lanes of
// the ring with one end square between them, and the home row down the middle.
// Everything is laid out for the bottom arm (red) and rotated for the others.

export const BOARD = 19
const C = BOARD / 2

export type Pt = { x: number; y: number }

/** Turns a point a quarter turn counter-clockwise about the board's centre, `times` times. */
function rotate(p: Pt, times: number): Pt {
  let { x, y } = p
  for (let i = 0; i < times; i++) [x, y] = [y - C + C, -(x - C) + C]
  return { x, y }
}

const cell = (x: number, y: number): Pt => ({ x: x + 0.5, y: y + 0.5 })

/** Centre of ring square `abs` (0..67). */
export function ringPoint(abs: number): Pt {
  const arm = Math.floor(abs / ARM)
  const l = abs % ARM
  const bottom = l < 8 ? cell(8, 11 + l) : l === 8 ? cell(9, 18) : cell(10, 18 - (l - 9))
  return rotate(bottom, arm)
}

export const entryAbs = (arm: number) => (ARM * arm + 13) % RING
export const isSafe = (abs: number) =>
  [0, 1, 2, 3].some((a) => [0, 7, 12].some((k) => (entryAbs(a) + k) % RING === abs))

/** Where a pawn of colour arm `arm` stands (`nudge` slides one of two pawns sharing a square aside): progress p (-1 nest, 0..63 ring, 64..70 home row, 71 home). */
export function pawnPoint(arm: number, p: number, slot: number, nudge = 0): Pt {
  if (p === NEST) {
    const s = [cell(13, 13), cell(16, 13), cell(13, 16), cell(16, 16)][slot]
    return rotate({ x: s.x, y: s.y }, arm)
  }
  if (p === HOME) {
    // stacked in the centre, toward the colour's own side
    return rotate({ x: C + (slot - 1.5) * 0.34, y: C + 0.95 }, arm)
  }
  if (p > 63) return rotate(offset(cell(9, 17 - (p - 64)), nudge), arm)
  return offset(ringPoint((entryAbs(arm) + p) % RING), nudge)
}

function offset(p: Pt, n: number): Pt {
  return n ? { x: p.x + n, y: p.y } : p
}

/** Corner of the board a colour's nest fills (unit square origin, 8 x 8). */
export function nestOrigin(arm: number): Pt {
  const r = rotate({ x: 11, y: 11 }, arm)
  const far = rotate({ x: 19, y: 19 }, arm)
  return { x: Math.min(r.x, far.x), y: Math.min(r.y, far.y) }
}

export const PAWN = {
  red: { fill: '#d2402f', rim: '#7e1a12', lit: '#f08a74' },
  blue: { fill: '#3b78c8', rim: '#16396b', lit: '#8db6ea' },
  yellow: { fill: '#e6b92f', rim: '#8a6a0c', lit: '#f7e08a' },
  green: { fill: '#3f9a5a', rim: '#17512c', lit: '#8fd3a1' },
} as Record<string, { fill: string; rim: string; lit: string }>

/** Splits "2/1+4" into the pawn index and the dice it uses. */
export function splitMove(m: string): { pawn: number; dice: string } | null {
  const [p, d] = m.split('/')
  return d === undefined ? null : { pawn: +p, dice: d }
}
