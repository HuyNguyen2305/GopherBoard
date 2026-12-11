import { Chess } from 'chess.js'
import { useEffect, useMemo, useRef, useState } from 'react'
import { Chessboard } from 'react-chessboard'
import type { CandidateUpdate, Color } from './api'
import { BOARD_COLORS } from './colors'

const SHOWN = 6 // two layers of three
const MATE = 100000 // the backend's mate score; a mate in n scores MATE - n
const MOVED = { boxShadow: 'inset 0 0 0 100px rgba(107, 31, 42, 0.45)' }
const TURN_MS = 800 // one full turn of a board
const TURN_EASE = 'cubic-bezier(0.77, 0, 0.175, 1)'
const SETTLE_MS = 2500 // show a half-scored list after this long

/** What one slot of the shelf shows; null is an empty seat waiting for a board. */
interface Item {
  position: string
  move: string
  score: number
  best: boolean
}
const keyOf = (i: Item | null) => (i ? `${i.position}|${i.move}` : 'wait')

function pawns(cp: number) {
  if (Math.abs(cp) > MATE / 2) return `${cp > 0 ? '' : '-'}#${MATE - Math.abs(cp)}`
  const v = (cp / 100).toFixed(1)
  return cp > 0 ? `+${v}` : v
}

/** One small board: the position after the option, its name and its score. */
function Face({ item, slot, orientation }: { item: Item; slot: number; orientation: Color }) {
  const { fen, san } = useMemo(() => {
    const chess = new Chess(item.position)
    const san = chess.move({ from: item.move.slice(0, 2), to: item.move.slice(2, 4), promotion: item.move[4] }).san
    return { fen: chess.fen(), san }
  }, [item.position, item.move])
  return (
    <>
      <div className="mini-board">
        <Chessboard
          options={{
            id: `mini-${slot}`,
            position: fen,
            allowDragging: false,
            showNotation: false,
            showAnimations: false, // the turn is the transition; pieces must not slide as well
            squareStyles: { [item.move.slice(0, 2)]: MOVED, [item.move.slice(2, 4)]: MOVED },
            boardOrientation: orientation,
            lightSquareStyle: { backgroundColor: BOARD_COLORS.light },
            darkSquareStyle: { backgroundColor: BOARD_COLORS.dark },
          }}
        />
      </div>
      <figcaption>
        <span>{san}</span>
        <span className={item.score >= 0 ? 'pos' : 'neg'}>{pawns(item.score)}</span>
      </figcaption>
    </>
  )
}

/** A seat on the shelf. When a newer board takes the seat, the whole board
 * turns a full 360° about its upright axis and the face is swapped while it is
 * edge-on and hidden, so one board turns into the next with no reload. */
function Slot({ item, slot, orientation }: { item: Item | null; slot: number; orientation: Color }) {
  const ref = useRef<HTMLElement>(null)
  const [shown, setShown] = useState(item)
  const [turned, setTurned] = useState(0) // bumps when a turn ends, to look again
  const turning = useRef(false)
  const wanted = useRef(item)
  const swap = useRef<ReturnType<typeof setTimeout>>(undefined)

  useEffect(() => {
    wanted.current = item
    if (turning.current) return // the turn in flight picks up the latest when it ends
    if (keyOf(item) === keyOf(shown)) return
    const el = ref.current
    if (!el || matchMedia('(prefers-reduced-motion: reduce)').matches) {
      swap.current = setTimeout(() => setShown(wanted.current), 0) // no turn: swap at once
      return
    }
    turning.current = true
    const delay = slot * 70 // a ripple across the shelf, not a lockstep
    const turn = el.animate(
      [{ transform: 'perspective(1000px) rotateY(0deg)' }, { transform: 'perspective(1000px) rotateY(360deg)' }],
      { duration: TURN_MS, delay, easing: TURN_EASE },
    )
    swap.current = setTimeout(() => setShown(wanted.current), delay + TURN_MS / 2)
    turn.onfinish = () => {
      turning.current = false
      setTurned((n) => n + 1)
    }
  }, [item, shown, slot, turned])

  useEffect(() => () => clearTimeout(swap.current), [])

  const view = keyOf(item) === keyOf(shown) ? item : shown // same board: take its newest details
  if (!view) {
    return (
      <figure ref={ref} className="mini waiting" aria-hidden="true">
        <div className="mini-board" />
        <figcaption><span>…</span></figcaption>
      </figure>
    )
  }
  return (
    <figure
      ref={ref}
      className={`mini${view.best ? ' best' : ''}`}
      aria-label={`${view.move}, ${pawns(view.score)}${view.best ? ', the pick' : ''}`}
    >
      <Face item={view} slot={slot} orientation={orientation} />
    </figure>
  )
}

/** Your options: while it is your turn the engine scores every move you could
 * play. The shelf holds the last list until the new one is ready, then every
 * board turns over to its newer one. After you move it keeps that list and
 * outlines the move you chose. */
export function Shelf({ update, position, myTurn, played, orientation }: {
  update: CandidateUpdate | null
  position: string // the game's current position
  myTurn: boolean
  played?: string // UCI of your last move
  orientation: Color
}) {
  const fresh = update?.position === position
  const done = !!update && update.candidates.length >= update.total
  const [settled, setSettled] = useState('') // the position whose half-scored list we gave in and showed
  const [held, setHeld] = useState<CandidateUpdate | null>(null)

  // Scoring can be cut short (a timeout); show what there is rather than wait for ever.
  useEffect(() => {
    if (!myTurn || !fresh || done) return
    const t = setTimeout(() => setSettled(position), SETTLE_MS)
    return () => clearTimeout(t)
  }, [myTurn, fresh, done, position])

  const reveal = myTurn && fresh && (done || settled === position)
  if (reveal && held !== update) setHeld(update) // remember the list for while the next one is weighed
  const shown = reveal ? update : held

  const top = shown?.candidates.slice(0, SHOWN) ?? []
  const pick = reveal ? top[0]?.move : played
  const items: (Item | null)[] = top.map((c) => ({
    position: shown!.position,
    move: c.move,
    score: c.score,
    best: c.move === pick,
  }))
  while (myTurn && !shown && items.length < SHOWN) items.push(null)

  const scored = fresh ? update.candidates.length : 0
  const sub = !myTurn
    ? shown ? 'What you could have played' : 'Your options appear on your turn.'
    : reveal
      ? `${update!.candidates.length} moves scored`
      : fresh
        ? `Weighing your moves… ${scored} of ${update!.total}`
        : 'Weighing your moves…'

  return (
    <section className={`options${reveal ? '' : ' past'}`} aria-label="Your options">
      <h2>Your options</h2>
      <p className="sub" aria-live="polite">{sub}</p>
      {items.length > 0 && (
        <div className="layer fav">
          <h3 className="caps">Favourites</h3>
          <div className="minis">
            {items.slice(0, 3).map((it, i) => <Slot key={i} slot={i} item={it} orientation={orientation} />)}
          </div>
        </div>
      )}
      {items.length > 3 && (
        <div className="layer">
          <h3 className="caps">Also worth a look</h3>
          <div className="minis">
            {items.slice(3).map((it, i) => <Slot key={i + 3} slot={i + 3} item={it} orientation={orientation} />)}
          </div>
        </div>
      )}
    </section>
  )
}
