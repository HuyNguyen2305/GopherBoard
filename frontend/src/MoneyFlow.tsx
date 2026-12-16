import { useState, type CSSProperties } from 'react'
import { SEAT_HUE } from './dominoes'
import { FLOW_CATS, FLOW_LABEL, money, type FlowRow } from './estates'
import { PieceIcon } from './Pieces'

// What each category adds to or takes from a seat. Rent and Fortune cards run both ways.
const IN: number[] = [0, 1, 2, 3]
const OUT: number[] = [1, 2, 4, 5, 6]

/** How a player earns and loses money, by category. Choose a player with the piece buttons. */
export function MoneyFlow({ flow, seats, name, me }: { flow: FlowRow[]; seats: string[]; name: (seat: number) => string; me: number }) {
  const [pick, setPick] = useState<number | null>(null)
  const who = pick ?? me
  const f = flow[who]
  if (!f) return null
  const sum = (a: number[]) => a.reduce((n, v) => n + v, 0)
  const total = (side: number[], cats: number[]) => cats.reduce((n, c) => n + side[c], 0)
  const net = total(f.in, IN) - total(f.out, OUT)
  const max = Math.max(1, ...IN.map((c) => f.in[c]), ...OUT.map((c) => f.out[c]))
  const lines = (cats: number[], side: number[], kind: 'in' | 'out') => (
    <ul className={`mf-col ${kind}`}>
      {cats.map((c) => (
        <li key={c} className={side[c] === 0 ? 'zero' : ''}>
          <span className="mf-label">{FLOW_LABEL[FLOW_CATS[c]]}</span>
          <span className="mf-bar" aria-hidden="true"><i style={{ width: `${(side[c] / max) * 100}%` }} /></span>
          <span className="mf-val">{kind === 'in' ? '+' : '−'}{money(side[c])}</span>
        </li>
      ))}
    </ul>
  )
  return (
    <section className="moneyflow" aria-label="Money flow" style={{ '--seat': SEAT_HUE[seats[who]] } as CSSProperties}>
      <h2 className="turnline">Money flow</h2>
      <div className="mf-pick" role="group" aria-label="Whose money">
        {seats.map((c, i) => (
          <button key={c} className={i === who ? 'on' : ''} aria-pressed={i === who} aria-label={name(i)} style={{ '--seat': SEAT_HUE[c] } as CSSProperties} onClick={() => setPick(i)}>
            <span className="swatch pc" aria-hidden="true"><PieceIcon seat={c} /></span>
          </button>
        ))}
      </div>
      <p className="mf-net">
        Cash change for {name(who)}: <b className={net >= 0 ? 'up' : 'down'}>{net >= 0 ? '+' : '−'}{money(Math.abs(net))}</b>
        <span>in {money(total(f.in, IN))}, out {money(sum(OUT.map((c) => f.out[c])))} (buying counts as out)</span>
      </p>
      <h3>Money in</h3>
      {lines(IN, f.in, 'in')}
      <h3>Money out</h3>
      {lines(OUT, f.out, 'out')}
    </section>
  )
}
