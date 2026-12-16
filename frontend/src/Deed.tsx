import type { CSSProperties, ReactNode } from 'react'
import { SEAT_HUE } from './dominoes'
import { BOARD, GROUP_INK, GROUP_NAME, money, rentNow, type EstatesPosition } from './estates'

/** A property's title deed, printed like the card in the box: a colour band, the rent table with today's row lit, a stamp for who owns it. */
export function Deed({ sq, pos, ownerName, ownerSeat, compact, children }: { sq: number; pos: EstatesPosition; ownerName: string | null; ownerSeat: string | null; compact?: boolean; children: ReactNode }) {
  const s = BOARD[sq]
  const now = rentNow(pos, sq)
  const h = pos.houses[sq]
  const ink = s.group !== undefined ? GROUP_INK[s.group] : '#2a2a24'
  const rows: [string, number | string, boolean][] =
    s.kind === 'prop'
      ? [['Rent', s.rent![0], h === 0 && now === s.rent![0]], ['With the whole set', s.rent![0] * 2, h === 0 && now === s.rent![0] * 2], ...[1, 2, 3, 4].map((n): [string, number, boolean] => [`${n} ${n === 1 ? 'house' : 'houses'}`, s.rent![n], h === n]), ['Hotel', s.rent![5], h === 5]]
      : s.kind === 'rail'
        ? [1, 2, 3, 4].map((n): [string, number, boolean] => [`${n} ${n === 1 ? 'station' : 'stations'} owned`, 25 << (n - 1), false])
        : [['One utility', '4 × the dice', false], ['Both utilities', '10 × the dice', false]]
  const light = s.group === 1 || s.group === 5
  const owned = pos.mort[sq] ? 'Mortgaged' : ownerName ? `Owned by ${ownerName}` : null
  if (compact) { // just the colour band and the name: the rest of the card would not fit beside an auction
    return (
      <section className="deed compact" aria-label={`Title deed: ${s.name}`}>
        <header style={{ '--band': ink } as CSSProperties} className={light ? 'lightink' : ''}>
          <small>{s.group !== undefined ? GROUP_NAME[s.group] : s.kind === 'rail' ? 'Station' : 'Utility'} · {money(s.price!)}</small>
          <h3>{s.name}</h3>
        </header>
        {children}
      </section>
    )
  }
  return (
    <section className="deed" aria-label={`Title deed: ${s.name}`}>
      <header style={{ '--band': ink } as CSSProperties} className={light ? 'lightink' : ''}>
        <small>Title deed · {s.group !== undefined ? GROUP_NAME[s.group] : s.kind === 'rail' ? 'Station' : 'Utility'}</small>
        <h3>{s.name}</h3>
      </header>
      <dl>
        {rows.map(([k, v, on]) => (
          <div key={k} className={on ? 'now' : ''}>
            <dt>{k}</dt>
            <dd>{typeof v === 'number' ? money(v) : v}</dd>
          </div>
        ))}
      </dl>
      <p className="foot">
        {s.kind === 'prop' && <>A house costs {money(s.house!)}. </>}Mortgage value {money(s.price! / 2)}.
      </p>
      {owned ? (
        <p className={`stamp${pos.mort[sq] ? ' mort' : ''}`} style={ownerSeat ? ({ '--seat': SEAT_HUE[ownerSeat] } as CSSProperties) : undefined}>{owned}</p>
      ) : (
        <p className="forsale">For sale · {money(s.price!)}</p>
      )}
      {children}
    </section>
  )
}
