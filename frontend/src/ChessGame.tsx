import { Chess, type Square } from 'chess.js'
import { useMemo, useState, type CSSProperties } from 'react'
import { Chessboard } from 'react-chessboard'
import type { Color } from './api'
import { BOARD_COLORS } from './colors'

interface Props {
  fen: string
  orientation: Color
  canMove: boolean
  lastMove?: string // UCI, e.g. "e2e4"; its two squares are tinted
  onMove: (uci: string) => void
}

const LAST: CSSProperties = { boxShadow: 'inset 0 0 0 100px rgba(107, 31, 42, 0.28)' }
const SELECTED: CSSProperties = { boxShadow: 'inset 0 0 0 100px rgba(107, 31, 42, 0.45)' }
// A dot marks an empty target; a ring marks a capture, so it reads without colour.
const DOT: CSSProperties = { background: 'radial-gradient(circle, rgba(107, 31, 42, 0.6) 22%, transparent 24%)' }
const RING: CSSProperties = {
  background: 'radial-gradient(circle, transparent 58%, rgba(107, 31, 42, 0.6) 60% 80%, transparent 82%)',
}

/** Chess board: click a piece to see where it can go, then click a dot, or
 * just drag. chess.js checks moves locally for instant feedback; the Go
 * server is still the authority and validates every move again. The parent
 * keys this by position, so the selection resets after every move. */
export function ChessGame({ fen, orientation, canMove, lastMove, onMove }: Props) {
  const chess = useMemo(() => new Chess(fen), [fen])
  const [selected, setSelected] = useState<Square | null>(null)
  const targets = useMemo(() => (selected ? chess.moves({ square: selected, verbose: true }) : []), [chess, selected])

  const play = (from: Square, to: Square) => {
    const m = chess.moves({ square: from, verbose: true }).find((x) => x.to === to)
    if (!m) return false
    onMove(m.from + m.to + (m.promotion ?? '')) // promotion is always a queen for now
    return true
  }

  const squareStyles: Record<string, CSSProperties> = {}
  if (lastMove) {
    squareStyles[lastMove.slice(0, 2)] = LAST
    squareStyles[lastMove.slice(2, 4)] = LAST
  }
  if (selected) squareStyles[selected] = SELECTED
  for (const t of targets) squareStyles[t.to] = { ...squareStyles[t.to], ...(t.captured ? RING : DOT) }

  const select = (square: Square) => setSelected(chess.get(square)?.color === chess.turn() ? square : null)

  return (
    <Chessboard
      options={{
        position: fen,
        squareStyles,
        boardOrientation: orientation,
        allowDragging: canMove,
        lightSquareStyle: { backgroundColor: BOARD_COLORS.light },
        darkSquareStyle: { backgroundColor: BOARD_COLORS.dark },
        alphaNotationStyle: { fontSize: 11, fontWeight: 600, opacity: 0.7 },
        numericNotationStyle: { fontSize: 11, fontWeight: 600, opacity: 0.7 },
        animationDurationInMs: 180,
        onPieceDrag: ({ square }) => canMove && square && select(square as Square),
        onSquareClick: ({ square }) => {
          if (!canMove) return
          if (selected && play(selected, square as Square)) return
          select(square as Square)
        },
        onPieceDrop: ({ sourceSquare, targetSquare }) =>
          canMove && !!targetSquare && play(sourceSquare as Square, targetSquare as Square),
      }}
    />
  )
}
