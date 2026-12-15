import type { CSSProperties } from 'react'

// Pip spots on one 32 x 32 half of a tile.
const TL = [9, 9], TR = [23, 9], ML = [9, 16], MR = [23, 16], C = [16, 16], BL = [9, 23], BR = [23, 23], TM = [16, 9], BM = [16, 23]
const SPOTS = [[], [C], [TL, BR], [TL, C, BR], [TL, TR, BL, BR], [TL, TR, C, BL, BR], [TL, TR, ML, MR, BL, BR]]
// A six is two columns of three on an upright tile and two rows of three on a lying one.
const SIX_LYING = [TL, TM, TR, BL, BM, BR]

function Half({ n, at, lying }: { n: number; at: number[]; lying: boolean }) {
  const spots = n === 6 && lying ? SIX_LYING : SPOTS[n]
  return (
    <>
      {spots.map(([x, y], i) => (
        <circle key={i} cx={x + at[0]} cy={y + at[1]} r={3} />
      ))}
    </>
  )
}

/** One ivory domino. `dir` is how it lies: "h" lying (2:1) or "v" standing (1:2). Its width fills the parent. */
export function Tile({ a, b, dir = 'h', className = '' }: { a: number; b: number; dir?: 'h' | 'v'; className?: string }) {
  const lying = dir === 'h'
  return (
    <span className={`dt ${dir} ${className}`}>
      <svg viewBox={lying ? '0 0 64 32' : '0 0 32 64'} aria-hidden="true" focusable="false">
        {lying ? <line x1="32" y1="5" x2="32" y2="27" /> : <line x1="5" y1="32" x2="27" y2="32" />}
        <Half n={a} at={[0, 0]} lying={lying} />
        <Half n={b} at={lying ? [32, 0] : [0, 32]} lying={lying} />
      </svg>
    </span>
  )
}

/** A tile face down: the lid of the game box in miniature, in a seat's colour. */
export function TileBack({ dir = 'v', hue, className = '' }: { dir?: 'h' | 'v'; hue?: string; className?: string }) {
  return <span className={`dt back ${dir} ${className}`} style={hue ? ({ '--seat': hue } as CSSProperties) : undefined} aria-hidden="true" />
}
