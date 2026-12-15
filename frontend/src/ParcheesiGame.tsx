import { useEffect, useMemo, useRef, useState } from 'react'
import type { Seat as Color, Game } from './api'
import { RulesButton } from './Rules'
import {
  BOARD, NEST, PAWN, SEATS, entryAbs, homeCount, isSafe, nestOrigin, parsePosition, pawnPoint, ringPoint, splitMove,
} from './parcheesi'

const TINT: Record<string, string> = { red: '#eab5a8', blue: '#aec6e6', yellow: '#f0d98f', green: '#a9d3b4' }
const PIPS: Record<number, number[]> = {
  0: [], 1: [4], 2: [0, 8], 3: [0, 4, 8], 4: [0, 2, 6, 8], 5: [0, 2, 4, 6, 8], 6: [0, 2, 3, 5, 6, 8],
}

// A horse's head in profile, drawn on a 100 x 100 sheet, facing right, standing on y = 92.
const HEAD =
  'M22 92 C20 74 22 56 30 42 C33 34 35 28 38 22 L39 5 L47 16 C49 12 52 8 54 3 L58 16 C66 20 76 32 84 48 C88 54 92 58 94 64 C95 70 91 75 85 75 C80 74 76 72 72 68 C66 64 62 62 56 62 C54 68 55 78 62 86 L72 92 Z'
const MANE =
  'M38 22 C32 30 30 38 28 46 L33 46 C30 54 28 62 27 70 L33 69 C30 78 28 84 27 92 L38 92 C37 80 38 70 42 58 C46 46 46 34 46 22 Z'
// A horseshoe, open end up, about 0.6 wide, centred on 0,0.
const SHOE = 'M-0.2 -0.2 C-0.34 0.08 -0.14 0.3 0 0.3 C0.14 0.3 0.34 0.08 0.2 -0.2'

function Horse({ colour }: { colour: string }) {
  return (
    <g transform="translate(-0.62 -0.7) scale(0.0118)">
      <ellipse cx="50" cy="92" rx="34" ry="7" fill="rgba(0,0,0,0.3)" />
      <path d={HEAD} fill={`url(#pg-${colour})`} stroke={PAWN[colour].rim} strokeWidth={3} strokeLinejoin="round" />
      <path d={MANE} fill={PAWN[colour].rim} opacity={0.7} />
      <path d="M62 30 Q66 27 70 31 Q66 33 62 30Z" fill="#241008" />
      <ellipse cx="89" cy="66" rx="2.2" ry="1.5" fill="#241008" />
    </g>
  )
}

/** A horse's head in a small svg, for the seat list and the turn heading. */
export function HorseIcon({ colour, size = 28 }: { colour: string; size?: number }) {
  const c = PAWN[colour]
  return (
    <svg width={size} height={size} viewBox="0 0 100 100" aria-hidden="true">
      <path d={HEAD} fill={c.fill} stroke={c.rim} strokeWidth={5} strokeLinejoin="round" />
      <path d={MANE} fill={c.rim} opacity={0.7} />
      <path d="M62 30 Q66 27 70 31 Q66 33 62 30Z" fill="#241008" />
    </svg>
  )
}

export function Die({ n, spent, rolling }: { n: number; spent?: boolean; rolling?: boolean }) {
  return (
    <span className={`die${spent ? ' spent' : ''}${rolling ? ' rolling' : ''}`} role="img" aria-label={n ? `${n}${spent ? ', played' : ''}` : 'not rolled yet'}>
      {Array.from({ length: 9 }, (_, i) => <i key={i} className={PIPS[n].includes(i) ? 'on' : ''} />)}
    </span>
  )
}

/** Tumbles the dice for a moment (random faces), then settles on the real ones. */
function useTumble(count: number) {
  const [faces, setFaces] = useState<number[] | null>(null)
  const timers = useRef<{ tick?: number; stop?: number }>({})
  const clear = () => { clearInterval(timers.current.tick); clearTimeout(timers.current.stop) }
  useEffect(() => clear, [])
  const start = () => {
    clear()
    const shake = () => setFaces(Array.from({ length: count }, () => 1 + Math.floor(Math.random() * 6)))
    shake()
    timers.current.tick = window.setInterval(shake, 90)
    timers.current.stop = window.setTimeout(() => { clear(); setFaces(null) }, 700)
  }
  return { tumbling: faces !== null, faces, start }
}

/** The board: a 19 x 19 grid drawn for the bottom arm and turned for the rest (see parcheesi.ts). */
function Board({ pos, movable, onPick }: {
  pos: ReturnType<typeof parsePosition>
  movable: Set<string> // "colour:horse" of horses the chosen die can move
  onPick: (horse: number) => void
}) {
  const entries = new Map(SEATS.map((c, a) => [entryAbs(a), c]))
  const seen = new Map<string, number>() // horses sharing a square stand side by side
  return (
    <svg className="pboard" viewBox={`0 0 ${BOARD} ${BOARD}`} role="group" aria-label="Parcheesi board">
      <defs>
        {SEATS.map((c) => (
          <linearGradient key={c} id={`pg-${c}`} x1="0.2" y1="0" x2="0.8" y2="1">
            <stop offset="0" stopColor={PAWN[c].lit} />
            <stop offset="0.5" stopColor={PAWN[c].fill} />
            <stop offset="1" stopColor={PAWN[c].rim} />
          </linearGradient>
        ))}
        <pattern id="hay" width="0.5" height="0.5" patternUnits="userSpaceOnUse" patternTransform="rotate(35)">
          <rect width="0.5" height="0.5" fill="#f3e6c0" />
          <rect width="0.5" height="0.12" fill="#e6d29a" />
        </pattern>
        <radialGradient id="rosette" cx="50%" cy="40%" r="60%">
          <stop offset="0" stopColor="#f7e3a3" />
          <stop offset="1" stopColor="#a98542" />
        </radialGradient>
      </defs>
      <rect width={BOARD} height={BOARD} fill="#5a3a22" />
      {SEATS.map((c, a) => {
        const o = nestOrigin(a)
        const playing = pos.colors.includes(c)
        return (
          <g key={c} opacity={playing ? 1 : 0.45}>
            {/* the ranch: a hay paddock inside a post-and-rail fence */}
            <rect x={o.x + 0.2} y={o.y + 0.2} width={7.6} height={7.6} rx={0.7} fill="url(#hay)" />
            <rect x={o.x + 0.2} y={o.y + 0.2} width={7.6} height={7.6} rx={0.7} fill={TINT[c]} opacity={0.55} />
            <rect x={o.x + 0.2} y={o.y + 0.2} width={7.6} height={7.6} rx={0.7} fill="none" stroke="#6b4426" strokeWidth={0.1} />
            <rect x={o.x + 0.2} y={o.y + 0.2} width={7.6} height={7.6} rx={0.7} fill="none" stroke="#4a2c16" strokeWidth={0.26} strokeDasharray="0.07 0.55" strokeLinecap="round" />
            {[0, 1, 2, 3].map((s) => {
              const p = pawnPoint(a, NEST, s)
              return (
                <g key={s} transform={`translate(${p.x} ${p.y + 0.12})`}>
                  <ellipse rx={0.62} ry={0.4} fill="rgba(74,44,22,0.22)" />
                  <path d={SHOE} fill="none" stroke="rgba(74,44,22,0.45)" strokeWidth={0.08} strokeLinecap="round" />
                </g>
              )
            })}
            {Array.from({ length: 7 }, (_, k) => {
              const p = pawnPoint(a, 64 + k, 0)
              return (
                <g key={k} transform={`translate(${p.x} ${p.y})`}>
                  <rect x={-0.5} y={-0.5} width={1} height={1} fill={TINT[c]} stroke="#8a6a3c" strokeWidth={0.04} />
                  <path d="M-0.2 0.12 L0 -0.1 L0.2 0.12" fill="none" stroke={PAWN[c].rim} strokeWidth={0.07} opacity={0.55} strokeLinecap="round" strokeLinejoin="round" transform={`rotate(${-90 * a})`} />
                </g>
              )
            })}
          </g>
        )
      })}
      {Array.from({ length: 68 }, (_, abs) => {
        const p = ringPoint(abs)
        const owner = entries.get(abs)
        return (
          <g key={abs} transform={`translate(${p.x} ${p.y})`}>
            <rect x={-0.5} y={-0.5} width={1} height={1} fill={owner ? TINT[owner] : abs % 2 ? '#f4ead6' : '#eadcba'} stroke="#8a6a3c" strokeWidth={0.04} />
            {isSafe(abs) && (
              <path d={SHOE} transform="scale(0.85)" fill="none" stroke={owner ? PAWN[owner].rim : '#a98542'} strokeWidth={0.09} strokeLinecap="round" />
            )}
          </g>
        )
      })}
      {SEATS.map((c, a) => {
        const pts = [[8, 11], [11, 11], [9.5, 9.5]].map(([x, y]) => {
          let [px, py] = [x, y]
          for (let i = 0; i < a; i++) [px, py] = [py, 19 - px]
          return `${px},${py}`
        })
        return <polygon key={c} points={pts.join(' ')} fill={PAWN[c].fill} stroke="#3a2a1c" strokeWidth={0.05} />
      })}
      <circle cx={9.5} cy={9.5} r={0.7} fill="url(#rosette)" stroke="#3a2a1c" strokeWidth={0.06} />
      <path d={SHOE} transform="translate(9.5 9.55) scale(0.8)" fill="none" stroke="#3a2a1c" strokeWidth={0.1} strokeLinecap="round" />
      {pos.colors.flatMap((c) => {
        const arm = SEATS.indexOf(c)
        return pos.pawns[c].map((p, pi) => {
          const key = `${arm}:${p}`
          const n = p >= 0 && p < 71 ? seen.get(key) ?? 0 : 0
          if (p >= 0 && p < 71) seen.set(key, n + 1)
          const twin = p >= 0 && p < 71 && pos.pawns[c].filter((q) => q === p).length === 2
          const pt = pawnPoint(arm, p, pi, twin ? (n === 0 ? -0.2 : 0.2) : 0)
          const can = movable.has(`${c}:${pi}`)
          const where = p === NEST ? 'in the ranch' : p === 71 ? 'home' : `${p} steps from its entry`
          return (
            <g
              key={`${c}${pi}`}
              className={`pawn${can ? ' can' : ''}`}
              style={{ transform: `translate(${pt.x}px, ${pt.y}px)` }}
              {...(can
                ? {
                    role: 'button', tabIndex: 0,
                    'aria-label': `${c} horse ${pi + 1}, ${where}. Move it`,
                    onClick: () => onPick(pi),
                    onKeyDown: (e: React.KeyboardEvent) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); onPick(pi) } },
                  }
                : {})}
            >
              {can && <circle className="halo" r={0.74} cy={-0.1} />}
              <g className="body"><Horse colour={c} /></g>
              {can && <circle r={0.85} cy={-0.1} fill="transparent" />}
            </g>
          )
        })
      })}
    </svg>
  )
}

const cap = (c: string) => c[0].toUpperCase() + c.slice(1)

/** The whole Parcheesi page: seats and log, the board, and the dice tray. */
export function ParcheesiTable({ game, humanColor, myTurn, legal, error, play, onExit }: {
  game: Game
  humanColor: Color
  myTurn: boolean
  legal: string[]
  error: string | null
  play: (move: string) => void
  onExit: () => void
}) {
  const pos = useMemo(() => parsePosition(game.position), [game.position])
  const [sel, setSel] = useState('')
  const [rolledFor, setRolledFor] = useState('') // the roll (its rng) the human has thrown
  const tumble = useTumble(pos.roll.length)
  const done = game.status !== 'ongoing'

  // The computer's dice tumble by themselves whenever it has a new roll.
  const { start } = tumble
  useEffect(() => {
    if (!myTurn && !done) start()
  }, [pos.rng, myTurn, done]) // eslint-disable-line react-hooks/exhaustive-deps

  const rolled = !myTurn || rolledFor === pos.rng
  const ready = myTurn && rolled && !tumble.tumbling && !done
  const mine = pos.pawns[humanColor] ?? []
  const onBoard = mine.some((p) => p >= 0 && p < 71)

  // The dice you can play, each with the horses that can use it.
  const options = useMemo(() => {
    const o = new Map<string, number[]>()
    for (const m of ready ? legal : []) {
      const s = splitMove(m)
      if (s) o.set(s.dice, [...(o.get(s.dice) ?? []), s.pawn])
    }
    return o
  }, [legal, ready])
  const keys = [...options.keys()].sort((a, b) => parseInt(b) - parseInt(a))
  const die = options.has(sel) ? sel : keys[0]
  const movable = new Set<string>()
  const pickable = options.get(die) ?? []
  for (const pi of pickable) mine.forEach((p, j) => p === mine[pi] && movable.add(`${humanColor}:${j}`))
  const mustPass = ready && legal.length === 1 && legal[0] === 'pass'
  const autoMove = ready && legal.length === 1 && legal[0] !== 'pass' && !onBoard // the first horse leaves the ranch by itself

  // Nothing to decide: with every horse still in the ranch the first move is bringing one out,
  // and a roll with no move is passed. Both play themselves after a short beat.
  const auto = ready && legal.length === 1 ? (legal[0] === 'pass' || !onBoard ? legal[0] : '') : ''
  useEffect(() => {
    if (!auto) return
    const t = window.setTimeout(() => play(auto), auto === 'pass' ? 1600 : 900)
    return () => clearTimeout(t)
  }, [auto, pos.rng, game.moves.length, play])

  // Which of the rolled dice are used up (what is left of `pending` is bonus and doubles moves).
  const left = [...pos.pending]
  const faces = pos.roll.map((n) => {
    const i = left.indexOf(n)
    if (i >= 0) left.splice(i, 1)
    return { n, spent: i < 0 }
  })
  const shown = !myTurn || rolled ? faces : faces.map(() => ({ n: 0, spent: false }))

  const name = (c: Color) => (c === humanColor ? 'You' : game.players.find((p) => p.color === c)?.name ?? c)
  const winner = done ? (game.status.replace('_won', '') as Color) : null
  const status = done
    ? winner === humanColor ? 'You win. All four horses are home.' : `${name(winner as Color)} wins.`
    : !myTurn ? `${name(game.turn)} is playing…`
    : !rolled ? 'Your turn: roll the dice.'
    : tumble.tumbling ? 'Rolling…'
    : mustPass ? 'No move with this roll.'
    : auto ? 'Out of the ranch it goes.'
    : keys.length > 1 ? 'Pick a die, then a horse.' : 'Pick a horse.'

  const roll = () => { setRolledFor(pos.rng); tumble.start() }

  return (
    <div className="page">
      <div className="left">
        <section className="score" aria-label="Seats">
          <h2>At the table</h2>
          <ul className="seats">
            {pos.colors.map((c) => (
              <li key={c} className={c === game.turn && !done ? 'turn' : ''}>
                <HorseIcon colour={c} size={22} />
                <span className="who">{name(c)}</span>
                <span className="home" aria-label={`${homeCount(pos, c)} of 4 horses home`}>{homeCount(pos, c)}/4 home</span>
              </li>
            ))}
          </ul>
        </section>
        <section className="score" aria-label="Moves">
          <h2>Moves</h2>
          <ol className="plog">
            {[...game.moves].reverse().slice(0, 14).map((m, i) => (
              <li key={game.moves.length - i}>
                <HorseIcon colour={m.by} size={16} />
                {m.move === 'pass' ? 'no move' : `horse ${+m.move.split('/')[0] + 1}, ${m.move.includes('+') ? 'out on ' : ''}${m.move.split('/')[1].replace('+', ' + ')}`}
              </li>
            ))}
            {game.moves.length === 0 && <li className="empty">No moves yet</li>}
          </ol>
        </section>
        <button className="leave" onClick={onExit}>← Leave the table</button>
        <RulesButton game="parcheesi" />
      </div>
      <div className="center">
        <div className="banner">
          <p className="say" role="status">
            {game.thinking && <span className="dotp" aria-hidden="true" />}
            {status}
          </p>
        </div>
        {error && <p className="error" role="alert">{error}</p>}
        <div className="board-frame parcheesi">
          <Board
            pos={pos}
            movable={autoMove ? new Set<string>() : movable}
            onPick={(pi) => die && play(`${options.get(die)?.find((m) => mine[m] === mine[pi]) ?? pi}/${die}`)}
          />
        </div>
      </div>
      <aside className="tray" aria-label="Dice">
        <h2 className="turnline">
          <HorseIcon colour={done ? (winner as string) : game.turn} size={34} />
          <span>{done ? `${cap(String(winner))} won` : game.turn === humanColor ? 'Your turn' : `${name(game.turn)}’s turn`}</span>
        </h2>
        <div className="well">
          {shown.map((f, i) => (
            <Die key={i} n={tumble.faces ? tumble.faces[i] : f.n} spent={f.spent && !tumble.tumbling} rolling={tumble.tumbling} />
          ))}
        </div>
        {rolled && !tumble.tumbling && !done && left.length > 0 && (
          <ul className="plays" aria-label="Also to play">
            {[...left].sort((x, y) => y - x).map((v, i) => <li key={i} className={v >= 10 ? 'bonus' : ''}>{v >= 10 ? `+${v} bonus` : `also ${v}`}</li>)}
          </ul>
        )}
        <div className="choose">
          {myTurn && !rolled && !done && <button className="deal" onClick={roll}>Roll the dice</button>}
          {keys.length > 1 && (
            <div role="radiogroup" aria-label="Which die to play" className="chips">
              {keys.map((k) => (
                <button key={k} role="radio" aria-checked={k === die} className={`chip${k === die ? ' on' : ''}`} onClick={() => setSel(k)}>
                  {k.includes('+') ? `${k} to enter` : +k >= 10 ? `+${k} bonus` : k}
                </button>
              ))}
            </div>
          )}
          {mustPass && <button className="chip" onClick={() => play('pass')}>Pass now</button>}
        </div>
      </aside>
    </div>
  )
}
