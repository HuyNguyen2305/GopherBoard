import { useEffect, useLayoutEffect, useMemo, useRef, useState, type CSSProperties } from 'react'
import type { Game, Seat } from './api'
import { COLS, SEAT_HUE, cellAt, handSize, leftPlays, nameOf, parsePosition, playable, type Tile as T } from './dominoes'
import { RulesButton } from './Rules'
import { Tile, TileBack } from './Tile'

const cap = (c: string) => c[0].toUpperCase() + c.slice(1)
const hue = (c: string) => ({ '--seat': SEAT_HUE[c] }) as CSSProperties
const EASE = 'cubic-bezier(0.23, 1, 0.32, 1)' // strong ease-out: the move answers at once, then settles
const calm = () => matchMedia('(prefers-reduced-motion: reduce)').matches
const norm = (t: T): T => ({ a: Math.min(t.a, t.b), b: Math.max(t.a, t.b) })

/** The tile as it lies on the line: its inner pip meets the open end it goes on. */
function laidOn(t: T, side: 'L' | 'R', end: number | null): T {
  if (end === null) return t
  if (side === 'L') return t.b === end ? t : { a: t.b, b: t.a }
  return t.a === end ? t : { a: t.b, b: t.a }
}

function describe(move: string, first: boolean) {
  if (move === 'draw') return 'drew a tile'
  if (move === 'pass') return 'passed'
  const [name, side] = move.split('@')
  return first ? `opened with ${name}` : `played ${name} on the ${side === 'L' ? 'left' : 'right'}`
}

/** Draw dominoes: your rack along the bottom, the snaking line on the baize, the boneyard beside it. */
export function DominoesTable({ game, humanColor, myTurn, legal, error, play, onExit }: {
  game: Game
  humanColor: Seat
  myTurn: boolean
  legal: string[]
  error: string | null
  play: (move: string) => Promise<void>
  onExit: () => void
}) {
  const pos = useMemo(() => parsePosition(game.position), [game.position])
  const [picked, setPicked] = useState<string | null>(null)
  const done = game.status !== 'ongoing'
  const me = (pos.colors as string[]).indexOf(humanColor)
  const rack = me >= 0 ? pos.hands[me] : { count: 0 }
  const sides = useMemo(() => playable(myTurn ? legal : []), [legal, myTurn])
  const sel = picked && sides.has(picked) ? picked : null // a tile that is no longer playable is let go
  const ready = myTurn && legal.length > 0 // the server's list has arrived: until then no tile is called unplayable
  const canDraw = myTurn && legal.includes('draw')
  const canPass = myTurn && legal.includes('pass')

  // Cells of the line, plus a ghost of the selected tile on each end it can go on.
  const left = leftPlays(game.moves)
  const lastMove = game.moves.at(-1)?.move
  const firstPlay = game.moves.findIndex((m) => m.move.includes('@'))
  const lastTile = lastMove?.includes('@') ? lastMove.split('@')[0] : null
  const ends = pos.line.length ? { l: pos.line[0].a, r: pos.line[pos.line.length - 1].b } : null
  const picked2 = sel ? { a: +sel[0], b: +sel[2] } : null
  const ghosts = picked2
    ? [...(sides.get(sel!) ?? [])].map((side) => {
        const p = !ends ? 0 : side === 'L' ? -left - 1 : pos.line.length - left
        return { side, p, tile: laidOn(picked2, side, ends ? (side === 'L' ? ends.l : ends.r) : null) }
      })
    : []
  const cells = [
    ...pos.line.map((t, i) => ({ key: nameOf(norm(t)), p: i - left, t, ghost: null as null | 'L' | 'R' })),
    ...ghosts.map((g) => ({ key: `g${g.side}`, p: g.p, t: g.tile, ghost: g.side })),
  ].map((c) => ({ ...c, cell: cellAt(c.p) }))
  const top = Math.min(0, ...cells.map((c) => c.cell.row))

  const name = (c: Seat) => (c === humanColor ? 'You' : (game.players.find((p) => p.color === c)?.name ?? cap(c)))
  const winner = done && game.status !== 'draw' ? (game.status.replace('_won', '') as Seat) : null
  const blocked = done && pos.hands.every((h) => handSize(h) > 0)
  const status = done
    ? blocked
      ? winner ? `Blocked. ${name(winner)} ${winner === humanColor ? 'win' : 'wins'} with the fewest pips.` : 'Blocked, and it is a draw.'
      : winner === humanColor ? 'You win. Your hand is empty.' : `${name(winner!)} wins. Their hand is empty.`
    : !myTurn ? `${name(game.turn)} ${game.turn === humanColor ? 'are' : 'is'} playing…`
    : canDraw ? 'No tile fits: draw from the boneyard.'
    : canPass ? 'Nothing fits and the boneyard is empty: pass.'
    : sel ? 'Pick an end of the line.'
    : 'Your move: pick a tile.'

  // A played tile flies from the rack to its place on the line, and the tiles left in the
  // rack slide together. Both are measured (FLIP): the layout changes first, then each element
  // is animated from where it was to where it now is.
  const flight = useRef<{ id: string; rect: DOMRect } | null>(null)
  const rackItems = useRef(new Map<string, HTMLElement>())
  const rackWas = useRef(new Map<string, DOMRect>())

  useLayoutEffect(() => {
    const now = new Map<string, DOMRect>()
    rackItems.current.forEach((el, id) => {
      const r = el.getBoundingClientRect()
      now.set(id, r)
      const was = rackWas.current.get(id)
      if (was && (was.left !== r.left || was.top !== r.top) && !calm()) {
        el.animate([{ transform: `translate(${was.left - r.left}px, ${was.top - r.top}px)` }, { transform: 'none' }], { duration: 240, easing: EASE })
      }
    })
    rackWas.current = now
  })

  /** Called when a tile of the line mounts: if it is the one just played, fly it in from the rack. */
  const land = (el: HTMLElement, id: string, face: T) => {
    const from = flight.current
    if (!from || from.id !== id) return
    flight.current = null
    if (calm()) return
    el.style.animation = 'none' // instead of the plain fade-in
    el.style.zIndex = '6'
    const to = el.getBoundingClientRect()
    const dx = from.rect.left + from.rect.width / 2 - (to.left + to.width / 2)
    const dy = from.rect.top + from.rect.height / 2 - (to.top + to.height / 2)
    const turn = face.a === +id[0] ? -90 : 90 // the standing tile lies down with its top pip on the left or right
    const fly = el.animate(
      [{ transform: `translate(${dx}px, ${dy}px) rotate(${turn}deg) scale(${from.rect.height / to.width})` }, { transform: 'none' }],
      { duration: 300, easing: EASE },
    )
    fly.onfinish = () => (el.style.zIndex = '')
  }

  // Escape lets go of a picked tile.
  useEffect(() => {
    if (!sel) return
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setPicked(null)
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [sel])

  const send = (id: string, side: string) => {
    const el = rackItems.current.get(id)
    if (el) flight.current = { id, rect: el.getBoundingClientRect() }
    setTimeout(() => flight.current?.id === id && (flight.current = null), 2000) // refused moves must not fly later
    setPicked(null)
    void play(`${id}@${side}`)
  }

  const pick = (id: string) => {
    const ends = sides.get(id)
    if (ends?.size === 1) return send(id, [...ends][0]) // only one place it can go: no need to ask
    setPicked(sel === id ? null : id)
    // The ends sit above the rack in the page, so a keyboard user would have to tab backwards to them.
    if (sel !== id) requestAnimationFrame(() => document.querySelector<HTMLButtonElement>('.slot')?.focus())
  }

  const others = pos.colors.map((c, i) => ({ c, n: handSize(pos.hands[i]), i })).filter((o) => o.c !== humanColor)

  return (
    <div className="page dom">
      <div className="left">
        <section className="score" aria-label="Seats">
          <h2>At the table</h2>
          <ul className="seats">
            {pos.colors.map((c, i) => (
              <li key={c} className={c === game.turn && !done ? 'turn' : ''}>
                <span className="swatch" style={hue(c)} aria-hidden="true" />
                <span className="who">{name(c)}</span>
                <span className="home">{handSize(pos.hands[i])} {handSize(pos.hands[i]) === 1 ? 'tile' : 'tiles'}</span>
              </li>
            ))}
          </ul>
        </section>
        <section className="score" aria-label="Moves">
          <h2>Moves</h2>
          <ol className="plog">
            {game.moves.map((m, i) => ({ m, i })).reverse().slice(0, 14).map(({ m, i }) => (
              <li key={i}>
                <span className="swatch" style={hue(m.by)} aria-hidden="true" />
                {describe(m.move, i === firstPlay)}
              </li>
            ))}
            {game.moves.length === 0 && <li className="empty">No moves yet</li>}
          </ol>
        </section>
        <button className="leave" onClick={onExit}>← Leave the table</button>
        <RulesButton game="dominoes" />
      </div>
      <div className="center">
        <div className="banner">
          <p className="say" role="status">
            {game.thinking && <span className="dotp" aria-hidden="true" />}
            {status}
          </p>
        </div>
        {error && <p className="error" role="alert">{error}</p>}
        <ul className="opps" aria-label="Opponents' hands">
          {others.map((o) => (
            <li key={o.c} className={o.c === game.turn && !done ? 'turn' : ''} style={hue(o.c)}>
              <span className="who">{name(o.c)}</span>
              <span className="backs" role="img" aria-label={`${o.n} tiles`}>
                {Array.from({ length: o.n }, (_, k) => <TileBack key={k} hue={SEAT_HUE[o.c]} />)}
              </span>
            </li>
          ))}
        </ul>
        <div className="board-frame dominoes">
          <div className="baize" style={{ '--cols': COLS } as CSSProperties}>
            {cells.length === 0 && <p className="empty-line">The first tile goes down here.</p>}
            {cells.map(({ key, t, cell, ghost }) => {
              const face = cell.flip ? { a: t.b, b: t.a } : t
              const style = { gridRow: cell.row - top + 1, gridColumn: cell.col }
              return ghost ? (
                <button
                  key={key}
                  className="slot"
                  style={style}
                  aria-label={ends ? `Play ${sel} on the ${ghost === 'L' ? 'left' : 'right'} end` : `Play ${sel} as the first tile`}
                  onClick={() => sel && send(sel, ghost)}
                >
                  <Tile a={face.a} b={face.b} />
                </button>
              ) : (
                <div key={key} className={`laid${key === lastTile ? ' last' : ''}`} style={style} ref={(el) => { if (el) land(el, key, face) }}>
                  <Tile a={face.a} b={face.b} />
                </div>
              )
            })}
          </div>
        </div>
        <div className="rack-wrap">
          {'tiles' in rack ? (
            <ul className="rack" aria-label="Your tiles">
              {rack.tiles.map((t) => {
                const id = nameOf(t)
                const ok = sides.has(id)
                return (
                  <li key={id} ref={(el) => void (el ? rackItems.current.set(id, el) : rackItems.current.delete(id))}>
                    <button
                      className={`rt${sel === id ? ' sel' : ''}${ready && !ok ? ' dim' : ''}`}
                      aria-pressed={sel === id}
                      aria-disabled={ready && !ok}
                      aria-label={`${t.a} and ${t.b}${ready && !ok ? ', does not fit' : ''}`}
                      onClick={() => ok && pick(id)}
                    >
                      <Tile a={t.a} b={t.b} dir="v" />
                    </button>
                  </li>
                )
              })}
              {rack.tiles.length === 0 && <li className="empty-rack">Your hand is empty.</li>}
            </ul>
          ) : (
            <p className="note">You are watching: hands stay hidden.</p>
          )}
        </div>
      </div>
      <aside className="tray" aria-label="Boneyard">
        <h2 className="turnline">
          <span className="swatch big" style={hue(done ? (winner ?? game.turn) : game.turn)} aria-hidden="true" />
          <span>{done ? (winner ? `${cap(winner)} won` : 'A draw') : game.turn === humanColor ? 'Your turn' : `${name(game.turn)}’s turn`}</span>
        </h2>
        <div className="yard" role="img" aria-label={`${pos.yard} tiles in the boneyard`}>
          {pos.yard > 0 ? (
            <>
              <span className="pile">{[0, 1, 2].slice(0, Math.min(3, pos.yard)).map((k) => <TileBack key={k} dir="h" />)}</span>
              <b>{pos.yard}</b>
            </>
          ) : (
            <i>Empty</i>
          )}
        </div>
        <p className="yardnote">{pos.yard > 0 ? 'in the boneyard' : 'the boneyard is empty'}</p>
        <div className="choose">
          {canDraw && <button className="deal" onClick={() => void play('draw')}>Draw a tile</button>}
          {canPass && <button className="deal" onClick={() => void play('pass')}>Pass</button>}
        </div>
      </aside>
    </div>
  )
}
