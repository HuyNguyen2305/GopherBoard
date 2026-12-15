import { useLayoutEffect, useMemo, useRef, useState, type CSSProperties, type ReactNode } from 'react'
import type { Game, Seat } from './api'
import { SEAT_HUE } from './dominoes'
import {
  BOARD, GRID, GROUP_INK, GROUP_NAME, JAIL, MAX_ROUNDS, anchor, cellOf, describeMove, liftCost, money, parsePosition, rentNow,
  type EstatesPosition,
} from './estates'
import { Die } from './ParcheesiGame'
import { RulesButton } from './Rules'

const cap = (c: string) => c[0].toUpperCase() + c.slice(1)
const hue = (c: string) => ({ '--seat': SEAT_HUE[c] }) as CSSProperties
const calm = () => matchMedia('(prefers-reduced-motion: reduce)').matches
const buyable = (sq: number) => ['prop', 'rail', 'util'].includes(BOARD[sq].kind)

/** The squares a pawn passes on its way from one square to another, going forward round the board. */
function route(from: number, to: number) {
  const out = [from]
  for (let s = from; s !== to; ) out.push((s = (s + 1) % 40))
  return out
}

const GLYPHS: Record<string, string> = {
  rail: 'M7 3 5 21M17 3l2 18M6 8h12M5.5 14h13M5 19h14',
  fortune: 'M9 9a3 3 0 1 1 4.500 2.600C12.300 12.300 12 13 12 14.500M12 18.500v.1',
  go: 'M4 12h14M13 6l6 6-6 6',
  jail: 'M5 4h14v16H5ZM9 4v16M12 4v16M15 4v16',
  gojail: 'M12 3 4 7v5c0 4.500 3.200 7.800 8 9 4.800-1.200 8-4.500 8-9V7l-8-4ZM9 12l2 2 4-4',
  parking: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18ZM10 17V7h3a3 3 0 0 1 0 6h-3',
  tax: 'M6 4h12v16l-3-2-3 2-3-2-3 2V4ZM9 9h6M9 13h6',
  power: 'M13 2 5 13.500h6L10 22l8-11.500h-6L13 2Z',
  water: 'M12 3c3.500 4.400 6 7.200 6 10.400A6 6 0 0 1 6 13.400C6 10.200 8.500 7.400 12 3Z',
}

function Glyph({ kind, name }: { kind: string; name: string }) {
  const d = kind === 'util' ? (name.startsWith('Water') ? GLYPHS.water : GLYPHS.power) : GLYPHS[kind]
  if (!d) return null
  return <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d={d} /></svg>
}

/** A turned pawn: head, collar, waist and foot, shaded the same way whatever the seat colour. */
function Pawn() {
  return (
    <svg className="pw" viewBox="0 0 24 34" aria-hidden="true">
      <ellipse className="pw-shadow" cx="12" cy="31.200" rx="9.500" ry="2.300" />
      <path className="pw-body" d="M12 3.200a4.600 4.600 0 0 0-2.600 8.400c-1.600 1.500-2.300 4-3.100 7.400H5.600c-1.200 0-2 .9-2 2v1.800h16.800V21c0-1.100-.8-2-2-2h-.7c-.8-3.400-1.500-5.900-3.100-7.400A4.600 4.600 0 0 0 12 3.200ZM3.600 25.600h16.800c.9 0 1.600.7 1.600 1.600v2.200H2V27.200c0-.9.700-1.600 1.600-1.600Z" />
      <path className="pw-light" d="M12 3.200a4.600 4.600 0 0 0-2.600 8.400c-1.600 1.500-2.300 4-3.100 7.400H5.600c-1.200 0-2 .9-2 2v1.800h16.800V21c0-1.100-.8-2-2-2h-.7c-.8-3.400-1.500-5.900-3.100-7.400A4.600 4.600 0 0 0 12 3.200ZM3.600 25.600h16.800c.9 0 1.600.7 1.600 1.600v2.200H2V27.200c0-.9.700-1.600 1.600-1.600Z" fill="url(#pawn-shade)" />
      <ellipse cx="10.200" cy="7" rx="1.500" ry="2.200" fill="#fff" opacity=".55" transform="rotate(20 10.200 7)" />
      <path d="M6.200 19.200h11.600M4 25.600h16" stroke="rgba(0,0,0,.28)" strokeWidth=".8" fill="none" />
    </svg>
  )
}

/** One printed square. The colour band sits on the edge that faces the middle of the board. */
function Square({ sq, pos, focus, fresh, freshHouse, onPick }: { sq: number; pos: EstatesPosition; focus: boolean; fresh: boolean; freshHouse: boolean; onPick: (sq: number) => void }) {
  const s = BOARD[sq]
  const c = cellOf(sq)
  const o = pos.owner[sq]
  const h = pos.houses[sq]
  const style = { gridRow: c.row, gridColumn: c.col, '--band': s.group !== undefined ? GROUP_INK[s.group] : undefined, ...(o >= 0 ? hue(pos.seats[o]) : {}) } as CSSProperties
  const cls = `sq k-${s.kind} s-${c.side}${o >= 0 ? ' owned' : ''}${pos.mort[sq] ? ' mort' : ''}${focus ? ' focus' : ''}${fresh ? ' fresh' : ''}${freshHouse ? ' freshh' : ''}`
  const body = (
    <>
      {s.kind === 'prop' && (
        <span className="band" aria-hidden="true">
          {h === 5 ? <i className="hotel" /> : Array.from({ length: h }, (_, k) => <i key={k} className="house" />)}
        </span>
      )}
      <span className="txt">
        <span className="nm">{s.kind === 'go' ? 'Go' : s.name}</span>
        <Glyph kind={s.kind} name={s.name} />
        {s.kind === 'go' && <span className="pr">Collect $200</span>}
        {s.kind === 'tax' && <span className="pr">Pay {money(s.tax!)}</span>}
        {s.price && <span className="pr">{money(s.price)}</span>}
        {s.kind === 'jail' && <span className="pr">Just visiting</span>}
      </span>
      {pos.mort[sq] && <span className="mortmark" aria-hidden="true">Mortgaged</span>}
    </>
  )
  if (!buyable(sq)) return <div className={cls} style={style}>{body}</div>
  const label = `${s.name}, ${money(s.price!)}, ${o >= 0 ? `owned by ${pos.seats[o]}` : 'for sale'}${h ? (h === 5 ? ', hotel' : `, ${h} ${h === 1 ? 'house' : 'houses'}`) : ''}${pos.mort[sq] ? ', mortgaged' : ''}`
  return <button className={cls} style={style} aria-label={label} aria-pressed={focus} onClick={() => onPick(sq)}>{body}</button>
}

function Deed({ sq, pos, ownerName, children }: { sq: number; pos: EstatesPosition; ownerName: string | null; children: ReactNode }) {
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
  return (
    <section className="deed" aria-label={`Title deed: ${s.name}`}>
      <header style={{ background: ink }} className={s.group === 1 || s.group === 5 ? 'lightink' : ''}>
        <small>{s.group !== undefined ? GROUP_NAME[s.group] : s.kind === 'rail' ? 'Station' : 'Utility'}</small>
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
      <p className="who-owns">{pos.mort[sq] ? `Mortgaged by ${ownerName}` : ownerName ? `Owned by ${ownerName}` : `For sale, ${money(s.price!)}`}</p>
      {children}
    </section>
  )
}

/** Estates: a printed board with the dice, the pawns and the title deeds in the middle of it. */
export function EstatesTable({ game, humanColor, myTurn, legal, error, play, onExit }: {
  game: Game
  humanColor: Seat
  myTurn: boolean
  legal: string[]
  error: string | null
  play: (move: string) => Promise<void>
  onExit: () => void
}) {
  const pos = useMemo(() => parsePosition(game.position), [game.position])
  const me = (pos.seats as string[]).indexOf(humanColor)
  const done = game.status !== 'ongoing'
  const [picked, setPicked] = useState<number | null>(null)
  const can = (m: string) => myTurn && legal.includes(m)
  const name = (i: number) => (i === me ? 'You' : (game.players.find((p) => p.color === pos.seats[i])?.name ?? cap(pos.seats[i])))
  const winner = done && game.status !== 'draw' ? (game.status.replace('_won', '') as Seat) : null
  const standing = pos.out.filter((o) => !o).length

  // The square whose deed is on show: the one you just landed on, else the one you clicked.
  const focus = pos.phase === 'land' && myTurn ? pos.pos[me] : picked

  // What happened, in words. The server sends positions, not events, so the browser compares neighbours.
  const [seen, setSeen] = useState<{ count: number; pos: EstatesPosition; prev: EstatesPosition | null }>({ count: game.moves.length, pos, prev: null })
  const [log, setLog] = useState<{ by: string; text: string }[]>([])
  if (game.moves.length !== seen.count) {
    const last = game.moves.at(-1)
    const text = last && game.moves.length === seen.count + 1 ? describeMove(seen.pos, pos, pos.seats.indexOf(last.by as never), last.move, name) : null
    setSeen({ count: game.moves.length, pos, prev: seen.pos })
    if (text && last) setLog((l) => [{ by: last.by, text }, ...l].slice(0, 30))
  }

  // Pawns walk square by square (a jump to jail is one slide). The layout changes first, then each pawn is
  // animated from where it was to where it now is, through the squares in between.
  const boardRef = useRef<HTMLDivElement>(null)
  const pawns = useRef(new Map<number, HTMLElement>())
  const was = useRef<number[] | null>(null)
  useLayoutEffect(() => {
    const prev = was.current
    was.current = pos.pos
    const board = boardRef.current
    if (!prev || !board || calm()) return
    const w = board.clientWidth
    pos.pos.forEach((to, i) => {
      const from = prev[i]
      const el = pawns.current.get(i)
      if (from === to || !el) return
      const squares = pos.jail[i] > 0 && to === JAIL ? [from, to] : route(from, to)
      const end = anchor(to)
      const xy = (sq: number): [number, number] => {
        const a = anchor(sq)
        return [(a.x - end.x) * w, (a.y - end.y) * w]
      }
      const go = ([x, y]: [number, number]) => ({ transform: `translate(${x}px, ${y}px)` })
      // Each step is a small hop: a lifted frame halfway between two squares.
      const hop = 0.012 * w
      const frames = squares.flatMap((sq, k) => {
        const q = xy(sq)
        if (k === 0) return [go(q)]
        const p = xy(squares[k - 1])
        return [go([(p[0] + q[0]) / 2, (p[1] + q[1]) / 2 - hop]), go(q)]
      })
      const walk = Math.max(260, (squares.length - 1) * 110)
      el.animate(frames, { duration: walk, easing: 'linear' })
      el.firstElementChild?.animate(
        [{ transform: 'scale(1.14, 0.84)' }, { transform: 'scale(0.96, 1.07)', offset: 0.5 }, { transform: 'none' }],
        { duration: 300, delay: walk, easing: 'ease-out' },
      )
    })
  })

  const status = done
    ? game.status === 'draw'
      ? 'A tie in wealth at the round limit.'
      : `${winner === humanColor ? 'You win' : `${name((pos.seats as string[]).indexOf(winner!))} wins`}${standing > 1 ? ' with the most wealth at the round limit.' : ': everyone else is bankrupt.'}`
    : !myTurn ? `${name(pos.turn)} ${pos.turn === me ? 'are' : 'is'} playing…`
    : pos.phase === 'land' ? `You landed on ${BOARD[pos.pos[me]].name}: buy it for ${money(BOARD[pos.pos[me]].price!)}?`
    : pos.phase === 'after' ? 'Build, mortgage, or end your turn.'
    : pos.jail[me] > 0 ? 'You are in jail: roll for doubles, or pay the fine.'
    : pos.doubles > 0 ? 'Doubles! Roll again.'
    : 'Your turn: roll the dice.'

  const lastRoll = game.moves.at(-1)?.move === 'roll'
  const pick = (sq: number) => {
    setPicked((p) => (p === sq ? null : sq))
    // Narrow screens show the deed under the board: bring it into view (on a wide one it is hidden, so this does nothing).
    requestAnimationFrame(() => document.querySelector('.estage-below .deed')?.scrollIntoView({ block: 'nearest', behavior: calm() ? 'auto' : 'smooth' }))
  }

  const deedButtons = (sq: number) => {
    const s = BOARD[sq]
    const btn = (verb: string, text: string) => can(`${verb}:${sq}`) && <button key={verb} className="deal quiet" onClick={() => void play(`${verb}:${sq}`)}>{text}</button>
    return (
      <div className="deedact">
        {btn('build', pos.houses[sq] === 4 ? `Build a hotel · ${money(s.house ?? 0)}` : `Build a house · ${money(s.house ?? 0)}`)}
        {btn('sell', `Sell back · +${money((s.house ?? 0) / 2)}`)}
        {btn('mortgage', `Mortgage · +${money(s.price! / 2)}`)}
        {btn('unmortgage', `Lift the mortgage · ${money(liftCost(sq))}`)}
      </div>
    )
  }

  // What the middle of the board offers: the deed on show and the buttons for this moment.
  const stage = (
    <div className="estage">
      {focus !== null && buyable(focus) && (
        <Deed sq={focus} pos={pos} ownerName={pos.owner[focus] >= 0 ? name(pos.owner[focus]) : null}>
          {deedButtons(focus)}
        </Deed>
      )}
      <div className="eact">
        {can('buy') && <button className="deal" onClick={() => void play('buy')}>Buy for {money(BOARD[pos.pos[me]].price!)}</button>}
        {can('pass') && <button className="deal quiet" onClick={() => void play('pass')}>Pass</button>}
        {can('roll') && <button className="deal" onClick={() => void play('roll')}>{pos.doubles > 0 ? 'Roll again' : 'Roll the dice'}</button>}
        {can('jail-pay') && <button className="deal quiet" onClick={() => void play('jail-pay')}>Pay $50 to leave jail</button>}
        {can('end') && <button className="deal" onClick={() => void play('end')}>End turn</button>}
      </div>
    </div>
  )

  const mine = BOARD.flatMap((_, sq) => (pos.owner[sq] === me ? [sq] : []))

  return (
    <div className="page est">
      <div className="left">
        <section className="score" aria-label="Seats">
          <h2>At the table</h2>
          <ul className="seats">
            {pos.seats.map((c, i) => (
              <li key={c} className={`${i === pos.turn && !done ? 'turn' : ''}${pos.out[i] ? ' out' : ''}`}>
                <span className="swatch" style={hue(c)} aria-hidden="true" />
                <span className="who">{name(i)}<span className="sr"> is on {BOARD[pos.pos[i]].name}</span></span>
                <span className="home">{pos.out[i] ? 'bankrupt' : pos.jail[i] > 0 ? `jail · ${money(pos.cash[i])}` : money(pos.cash[i])}</span>
                {seen.prev && pos.cash[i] !== seen.prev.cash[i] && (
                  <b key={seen.count} className={`delta ${pos.cash[i] > seen.prev.cash[i] ? 'up' : 'down'}`} aria-hidden="true">
                    {pos.cash[i] > seen.prev.cash[i] ? '+' : '−'}{money(Math.abs(pos.cash[i] - seen.prev.cash[i]))}
                  </b>
                )}
              </li>
            ))}
          </ul>
          <p className="round">Round {Math.min(pos.round, MAX_ROUNDS)} of {MAX_ROUNDS}</p>
        </section>
        <section className="score" aria-label="What happened">
          <h2>What happened</h2>
          <ol className="plog">
            {log.slice(0, 12).map((e, i) => (
              <li key={i}>
                <span className="swatch" style={hue(e.by)} aria-hidden="true" />
                {e.text}
              </li>
            ))}
            {log.length === 0 && <li className="empty">Nothing yet</li>}
          </ol>
        </section>
        <button className="leave" onClick={onExit}>← Leave the table</button>
        <RulesButton game="estates" />
      </div>
      <div className="center">
        <div className="banner">
          <p className="say" role="status">
            {game.thinking && <span className="dotp" aria-hidden="true" />}
            {status}
          </p>
        </div>
        {error && <p className="error" role="alert">{error}</p>}
        <div className="board-frame estframe">
          <div className="eboard" ref={boardRef} style={{ gridTemplateColumns: GRID, gridTemplateRows: GRID }}>
            {BOARD.map((_, sq) => (
              <Square key={sq} sq={sq} pos={pos} focus={focus === sq} onPick={pick}
                fresh={!!seen.prev && seen.prev.owner[sq] !== pos.owner[sq]} freshHouse={!!seen.prev && seen.prev.houses[sq] !== pos.houses[sq]} />
            ))}
            <div className={`ecentre${focus !== null && buyable(focus) ? ' withdeed' : ''}`}>
              <p className="emark" aria-hidden="true">Estates</p>
              <div className="edice" key={game.moves.length}>
                <Die n={pos.dice[0]} rolling={lastRoll} />
                <Die n={pos.dice[1]} rolling={lastRoll} />
              </div>
              <div className="estage-in">{stage}</div>
            </div>
            <svg width="0" height="0" aria-hidden="true" style={{ position: 'absolute' }}>
              <defs>
                <linearGradient id="pawn-shade" x1="0" x2="1" y1="0" y2="0">
                  <stop offset="0" stopColor="#fff" stopOpacity=".38" />
                  <stop offset=".42" stopColor="#fff" stopOpacity="0" />
                  <stop offset="1" stopColor="#000" stopOpacity=".42" />
                </linearGradient>
              </defs>
            </svg>
            <div className="etoks" aria-hidden="true">
              {pos.seats.map((c, i) => {
                if (pos.out[i]) return null
                const a = anchor(pos.pos[i])
                // Seats share a square side by side along its strip (stacked on the side columns, whose strip is upright).
                const slot = pos.seats.length === 2 ? [-1, 1][i] : [-1, 1, -1, 1][i]
                const row = pos.seats.length > 2 ? (i < 2 ? -0.5 : 0.5) : 0
                const along = a.side === 'l' || a.side === 'r'
                const dx = (along ? row * 2 : slot * 1.5) / 100
                const dy = (along ? slot * 1.5 : row * 2) / 100
                return (
                  <span
                    key={c}
                    ref={(el) => void (el ? pawns.current.set(i, el) : pawns.current.delete(i))}
                    className={`tok${i === pos.turn && !done ? ' turn' : ''}${pos.jail[i] > 0 ? ' jailed' : ''}`}
                    style={{ ...hue(c), left: `${(a.x + dx) * 100}%`, top: `${(a.y + dy) * 100}%` }}
                  >
                    <span className="pw-wrap"><Pawn /></span>
                  </span>
                )
              })}
            </div>
          </div>
        </div>
        <div className="estage-below">{stage}</div>
      </div>
      <aside className="tray deeds" aria-label="Your deeds">
        <h2 className="turnline">Your deeds</h2>
        {mine.length === 0 ? (
          <p className="yardnote">You own nothing yet.</p>
        ) : (
          <ul>
            {mine.map((sq) => {
              const s = BOARD[sq]
              const h = pos.houses[sq]
              return (
                <li key={sq}>
                  <button className={focus === sq ? 'on' : ''} aria-pressed={focus === sq} onClick={() => pick(sq)}>
                    <i style={{ background: s.group !== undefined ? GROUP_INK[s.group] : '#2a2a24' }} aria-hidden="true" />
                    <span>{s.name}</span>
                    <em>{pos.mort[sq] ? 'mortgaged' : h === 5 ? 'hotel' : h > 0 ? `${h} ${h === 1 ? 'house' : 'houses'}` : ''}</em>
                  </button>
                </li>
              )
            })}
          </ul>
        )}
        <p className="yardnote">Click any property on the board, or a deed here, to read it. On your turn you can build and mortgage from its deed.</p>
      </aside>
    </div>
  )
}
