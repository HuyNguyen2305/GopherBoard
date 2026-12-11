import { useMemo, useState } from 'react'
import type { Color } from './api'

interface Props {
  position: string // "<turn>:<32 squares>", see backend/internal/engine/checkers/board.go
  orientation: Color
  legalMoves: string[] // e.g. "9-13", "9x18x27" (1-based squares)
  canMove: boolean
  lastMove?: string // e.g. "9x18x27"; every square on its path is highlighted
  onMove: (move: string) => void
}

// Row/col -> square index (0..31), matching the Go code. Light squares are -1.
function indexOf(r: number, c: number): number {
  return (r + c) % 2 === 0 ? -1 : r * 4 + Math.floor(c / 2)
}
function endpoints(move: string): [number, number] {
  const sq = move.split(/[-x]/).map((s) => Number(s) - 1)
  return [sq[0], sq[sq.length - 1]]
}

/** Custom CSS-grid checkers board with click-to-move. The parent keys it by
 * position, so the selection resets after every move. */
const PIECE_NAMES: Record<string, string> = { b: 'black man', B: 'black king', w: 'white man', W: 'white king' }

export function CheckersBoard({ position, orientation, legalMoves, canMove, lastMove, onMove }: Props) {
  const squares = position.slice(2)
  const [selected, setSelected] = useState<number | null>(null)

  const targets = useMemo(() => {
    const t = new Map<number, string>()
    for (const m of legalMoves) {
      const [from, to] = endpoints(m)
      if (from === selected && !t.has(to)) t.set(to, m)
    }
    return t
  }, [legalMoves, selected])
  const last = useMemo(() => new Set(lastMove?.split(/[-x]/).map((n) => Number(n) - 1)), [lastMove])
  const movable = useMemo(() => new Set(legalMoves.map((m) => endpoints(m)[0])), [legalMoves])

  const rows = [...Array(8).keys()]
  const order = orientation === 'white' ? rows : [...rows].reverse()

  return (
    <div className="checkers-board">
      {order.map((r) =>
        order.map((c) => {
          const i = indexOf(r, c)
          if (i < 0) return <div key={`${r}-${c}`} className="sq light" aria-hidden="true" />
          const piece = squares[i]
          const isTarget = targets.has(i)
          const isMovable = canMove && movable.has(i)
          const classes = ['sq', 'dark']
          if (i === selected) classes.push('selected')
          if (isTarget) classes.push('target')
          if (isMovable) classes.push('movable')
          if (last.has(i)) classes.push('last')
          const label = [
            `Square ${i + 1}`,
            piece !== '.' ? PIECE_NAMES[piece] : 'empty',
            i === selected ? 'selected' : isMovable ? 'can move' : isTarget ? 'move here' : '',
          ]
            .filter(Boolean)
            .join(', ')
          // Only squares you can act on are buttons, so Tab walks exactly the
          // useful ones and Enter/Space plays them.
          return (
            <button
              key={`${r}-${c}`}
              type="button"
              className={classes.join(' ')}
              disabled={!isMovable && !isTarget}
              aria-label={label}
              aria-pressed={isMovable ? i === selected : undefined}
              onClick={() => {
                const m = targets.get(i)
                if (m) onMove(m)
                else setSelected(isMovable ? i : null)
              }}
            >
              <span className="num" aria-hidden="true">{i + 1}</span>
              {piece !== '.' && (
                <span className={`piece ${piece.toLowerCase() === 'b' ? 'black' : 'white'}`} aria-hidden="true">
                  {piece === 'B' || piece === 'W' ? '♛' : ''}
                </span>
              )}
            </button>
          )
        }),
      )}
    </div>
  )
}
