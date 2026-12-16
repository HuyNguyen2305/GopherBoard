import type { EstateEvent } from './estates'

/** A Fortune card turned over in the middle of the board while its draw is being played. Keyed by the event, so each draw flips afresh. */
export function FortuneCard({ event, who }: { event: EstateEvent | null; who: string }) {
  if (!event) return null
  return (
    <div className="fcard-stage" key={event.seq} role="status" aria-label={`${who} drew a Fortune card`}>
      <div className="fcard">
        <div className="fcard-back" aria-hidden="true"><span>?</span></div>
        <div className="fcard-face">
          <small>Fortune</small>
          <p>{event.why}</p>
          <em>{who}</em>
        </div>
      </div>
    </div>
  )
}
