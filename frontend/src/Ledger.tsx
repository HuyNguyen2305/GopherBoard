import type { CSSProperties } from 'react'
import { SEAT_HUE } from './dominoes'
import { money } from './estates'
import type { LedgerLine } from './estatesDirector'

/** Every change, newest first: what happened, who gained or lost, and what each player holds after it. */
export function Ledger({ lines, seats, name }: { lines: LedgerLine[]; seats: string[]; name: (seat: number) => string }) {
  if (lines.length === 0) return <ol className="plog"><li className="empty">Nothing yet</li></ol>
  return (
    <ol className="plog ledger">
      {lines.slice(0, 14).map((l) => (
        <li key={l.seq}>
          <span className="swatch" style={{ '--seat': SEAT_HUE[seats[l.p]] } as CSSProperties} aria-hidden="true" />
          <span className="lg-text">{l.text}</span>
          {Object.entries(l.delta).map(([seat, d]) => (
            <b key={seat} className={`lg-delta ${d > 0 ? 'up' : 'down'}`}>
              {name(Number(seat))} {d > 0 ? '+' : '−'}{money(Math.abs(d))}
              <span className="sr"> now {money(l.balance[Number(seat)])}</span>
            </b>
          ))}
        </li>
      ))}
    </ol>
  )
}
