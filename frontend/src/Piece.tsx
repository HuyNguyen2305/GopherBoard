import { defaultPieces } from 'react-chessboard'

/** A chess piece drawing (the board's own art), for headings and game boxes. */
export function Piece({ piece, size }: { piece: string; size: number }) {
  return <span aria-hidden="true" style={{ display: 'inline-grid', width: size, height: size }}>{defaultPieces[piece]({ svgStyle: { width: size, height: size } })}</span>
}
