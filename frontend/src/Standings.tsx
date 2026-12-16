import { useState, type CSSProperties } from 'react'
import { SEAT_HUE } from './dominoes'
import { chartRange, money, spreadLabels, worthOf, type EstatesPosition } from './estates'
import { PieceIcon } from './Pieces'

const W = 250, H = 150, L = 36, R = 58, T = 8, B = 20

/** Who is ahead: net worth as a bar (cash, then what the properties are worth), and every seat's worth round by round. */
export function Standings({ pos, name }: { pos: EstatesPosition; name: (seat: number) => string }) {
  const [hover, setHover] = useState<number | null>(null)
  const worth = pos.seats.map((_, i) => (pos.out[i] ? 0 : worthOf(pos, i)))
  const top = Math.max(...worth, 1)
  const best = Math.max(...worth)
  const lead = worth.filter((w) => w === best).length === 1 ? worth.indexOf(best) : -1 // nobody is ahead in a tie
  const rows = pos.worth
  const { lo, hi } = chartRange(rows.flat())
  const x = (r: number) => L + (rows.length < 2 ? 0 : (r / (rows.length - 1)) * (W - L - R))
  const y = (v: number) => T + (1 - (v - lo) / (hi - lo)) * (H - T - B)
  // Names at the ends of the lines, pushed apart so two close ends stay readable.
  const labelY = spreadLabels(pos.seats.map((_, i) => y(rows.at(-1)?.[i] ?? 0)), 11)
  const near = (clientX: number, el: SVGSVGElement) => {
    const px = ((clientX - el.getBoundingClientRect().left) / el.clientWidth) * W
    return Math.max(0, Math.min(rows.length - 1, Math.round(((px - L) / (W - L - R)) * (rows.length - 1))))
  }
  return (
    <section className="score stand" aria-label="Standings">
      <h2>Standings</h2>
      <ul className="st-rows">
        {pos.seats.map((c, i) => {
          const cash = pos.out[i] ? 0 : Math.max(0, pos.cash[i])
          return (
            <li key={c} style={{ '--seat': SEAT_HUE[c] } as CSSProperties} className={pos.out[i] ? 'out' : ''}>
              <span className="swatch pc" aria-hidden="true"><PieceIcon seat={c} /></span>
              <span className="st-name">{name(i)}{i === lead && !pos.out[i] && <b className="st-lead"> · ahead</b>}</span>
              <span className="st-bar" aria-hidden="true">
                <i className="cash" style={{ width: `${(cash / top) * 100}%` }} />
                <i className="assets" style={{ width: `${((worth[i] - cash) / top) * 100}%` }} />
              </span>
              <span className="st-val">{pos.out[i] ? 'bankrupt' : money(worth[i])}</span>
            </li>
          )
        })}
      </ul>
      <p className="st-key"><i className="cash" /> cash <i className="assets" /> properties and houses</p>
      {rows.length < 2 ? (
        <p className="st-wait">The chart starts when round 2 begins.</p>
      ) : (
        <div className="st-chart">
          <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label={`Net worth by round. ${pos.seats.map((_, i) => `${name(i)} ${money(rows.at(-1)![i])}`).join(', ')}.`}
            onPointerMove={(e) => setHover(near(e.clientX, e.currentTarget))} onPointerLeave={() => setHover(null)}>
            {[lo, (lo + hi) / 2, hi].map((v) => (
              <g key={v}>
                <line className="st-grid" x1={L} x2={W - R + 6} y1={y(v)} y2={y(v)} />
                <text className="st-tick" x={L - 5} y={y(v) + 3} textAnchor="end">{money(v)}</text>
              </g>
            ))}
            <text className="st-tick" x={L} y={H - 4}>Round 1</text>
            <text className="st-tick" x={W - R} y={H - 4} textAnchor="end">{rows.length}</text>
            {pos.seats.map((c, i) => (
              <g key={c} style={{ '--seat': SEAT_HUE[c] } as CSSProperties}>
                <polyline className="st-line" points={rows.map((row, r) => `${x(r)},${y(row[i])}`).join(' ')} />
                <circle className="st-dot" cx={x(rows.length - 1)} cy={y(rows.at(-1)![i])} r="4" />
                <text className="st-end" x={W - R + 9} y={labelY[i] + 3}>{name(i)}</text>
              </g>
            ))}
            {hover !== null && <line className="st-cross" x1={x(hover)} x2={x(hover)} y1={T} y2={H - B} />}
          </svg>
          <table className="sr">
            <caption>Net worth at the start of each round</caption>
            <thead><tr><th>Round</th>{pos.seats.map((_, i) => <th key={i}>{name(i)}</th>)}</tr></thead>
            <tbody>{rows.map((row, r) => <tr key={r}><th>{r + 1}</th>{row.map((v, i) => <td key={i}>{money(v)}</td>)}</tr>)}</tbody>
          </table>
          {hover !== null && (
            <p className="st-tip" style={{ left: `${Math.min(72, Math.max(28, (x(hover) / W) * 100))}%` }}>
              <b>Round {hover + 1}</b>
              {pos.seats.map((c, i) => <span key={c}>{name(i)} {money(rows[hover][i])}</span>)}
            </p>
          )}
        </div>
      )}
    </section>
  )
}
