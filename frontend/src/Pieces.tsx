import type { ReactNode } from 'react'

/** Each seat plays one painted figure, so you can tell them apart by shape and not only by colour. */
const PIECE: Record<string, { art: () => ReactNode }> = {
  red: {
    art: () => (
      <>
        <ellipse cx="15" cy="23.600" rx="13" ry="3.800" />
        <path d="M8.400 23.200 9.600 6.800C9.700 5 11.600 3.800 15 3.800s5.300 1.200 5.400 3L21.600 23.200Z" />
        <path className="pw-trim" d="M9.100 19.200C12.500 20.600 17.500 20.600 20.900 19.200L21.200 16.400C17.700 17.800 12.300 17.800 8.800 16.400Z" />
      </>
    ),
  },
  blue: {
    art: () => (
      <>
        <path d="M2 22.600V19.600C2 18.200 3 17.400 4.400 17.200L9.400 16.600 12.400 11.800C12.800 11.200 13.400 10.800 14.200 10.800H18.400C19.200 10.800 19.800 11.200 20.200 11.800L22.200 16.200 26.200 17C27.400 17.200 28 18 28 19.200V22.600Z" />
        <path className="pw-glass" d="M13.600 12.600 11.400 16.200H16.200V12.600ZM17.800 12.600V16.200H21.200L19.600 12.600Z" />
        <circle className="pw-tyre" cx="8.800" cy="23.400" r="3.600" />
        <circle className="pw-tyre" cx="21.600" cy="23.400" r="3.600" />
        <circle className="pw-hub" cx="8.800" cy="23.400" r="1.300" />
        <circle className="pw-hub" cx="21.600" cy="23.400" r="1.300" />
      </>
    ),
  },
  yellow: {
    art: () => (
      <>
        <path d="M2.600 21.200H27.400L24 27.200H6Z" />
        <path d="M15.800 3.400C20.400 7.600 23.800 12.600 25 19.400H15.800Z" />
        <path className="pw-trim" d="M14.400 6.600V19.400H5.600C6.600 14.200 9.800 9.800 14.400 6.600Z" />
        <path className="pw-mast" d="M15.100 2.600V21.200" />
      </>
    ),
  },
  green: {
    art: () => (
      <>
        <path d="M6.600 14.200 3.200 8.200 8.400 11.600Z" />
        <rect x="6" y="12.600" width="16" height="9.400" rx="4.200" />
        <rect x="7.800" y="19.800" width="3.400" height="6.600" rx="1.200" />
        <rect x="17.200" y="19.800" width="3.400" height="6.600" rx="1.200" />
        <circle cx="22.200" cy="11.200" r="4.800" />
        <rect x="24.600" y="10.600" width="4.600" height="3.600" rx="1.600" />
        <path d="M19.600 8.200 21.800 3.400 24.200 8.600Z" />
        <path className="pw-trim" d="M18.600 14.200H21.400V17.400H18.600Z" />
        <circle className="pw-eye" cx="23.600" cy="10.400" r="0.900" />
      </>
    ),
  },
}

/** The small flat version for lists, in the seat's colour. */
export function PieceIcon({ seat }: { seat: string }) {
  return (
    <svg viewBox="0 0 30 30" aria-hidden="true">
      <g className="pw-body">{(PIECE[seat] ?? PIECE.red).art()}</g>
    </svg>
  )
}

/** The figure itself, standing on its own small shadow. The shade gradient is defined once, in the board. */
export function Piece({ seat }: { seat: string }) {
  const p = PIECE[seat] ?? PIECE.red
  return (
    <svg className={`pw pw-${seat}`} viewBox="0 0 30 30" aria-hidden="true">
      <ellipse className="pw-shadow" cx="15" cy="28.200" rx="11.500" ry="2" />
      <g className="pw-body">{p.art()}</g>
      <g className="pw-shine" fill="url(#pawn-shade)">{p.art()}</g>
    </svg>
  )
}
