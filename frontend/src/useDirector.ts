import { useEffect, useRef, useState } from 'react'
import type { EstateEvent, EstatesPosition } from './estates.ts'
import { applyEvent, beatMs, describeEvent, presentedOf, type LedgerLine, type Presented } from './estatesDirector.ts'

const calm = () => matchMedia('(prefers-reduced-motion: reduce)').matches

/**
 * Plays the events the server recorded one at a time, so each can be seen. `shown` is the table as the
 * events have taken it so far; while the queue is not empty `busy` is true and the player should wait.
 * When the queue empties, `shown` snaps to the server's position, so a slip here cannot last.
 * A position that lost events (a gap in `seq`, or the first one seen) is shown as it is.
 */
export function useDirector(pos: EstatesPosition, who: (seat: number) => string) {
  const [shown, setShown] = useState<Presented>(() => presentedOf(pos))
  const [playing, setPlaying] = useState<EstateEvent | null>(null)
  const [ledger, setLedger] = useState<LedgerLine[]>([])
  const [rollSeq, setRollSeq] = useState(0)
  // The seq the table has caught up with. While the server is ahead of it, the table is behind: busy.
  const [settled, setSettled] = useState(pos.seq)
  const cur = useRef(shown) // what is shown, readable inside timers
  const seen = useRef(pos.seq)
  const queue = useRef<EstateEvent[]>([])
  const timer = useRef<number | undefined>(undefined)
  const latest = useRef(pos)
  const whoRef = useRef(who)
  useEffect(() => { // timers read these, so they are kept current after each render
    latest.current = pos
    whoRef.current = who
  })

  const step = () => {
    const e = queue.current.shift()
    if (!e) {
      timer.current = undefined
      cur.current = presentedOf(latest.current)
      setShown(cur.current)
      setSettled(latest.current.seq)
      setPlaying(null)
      return
    }
    const before = cur.current
    cur.current = applyEvent(before, e)
    setShown(cur.current)
    setPlaying(e)
    if (e.kind === 'roll') setRollSeq(e.seq)
    const text = describeEvent(e, whoRef.current)
    if (text) {
      const delta: Record<number, number> = {}
      cur.current.cash.forEach((c, i) => { if (c !== before.cash[i]) delta[i] = c - before.cash[i] })
      setLedger((l) => [{ seq: e.seq, p: e.p, text, delta, balance: cur.current.cash }, ...l].slice(0, 60))
    }
    timer.current = window.setTimeout(step, beatMs(e, calm()))
  }

  useEffect(() => {
    const fresh = pos.log.filter((e) => e.seq > seen.current)
    if (pos.seq === seen.current) return
    if (fresh.length === 0 || fresh[0].seq !== seen.current + 1) {
      // Events were lost (a long absence, a restart): show the server's table, nothing to replay.
      queue.current = []
      window.clearTimeout(timer.current)
      timer.current = undefined
      cur.current = presentedOf(pos)
      setShown(cur.current)
      setSettled(pos.seq)
      setPlaying(null)
    } else {
      queue.current.push(...fresh)
      if (timer.current === undefined) step()
    }
    seen.current = pos.seq
    // step reads everything through refs, so it is stable
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pos])

  useEffect(() => () => window.clearTimeout(timer.current), [])

  return { shown, playing, busy: playing !== null || settled !== pos.seq, ledger, rollSeq }
}
