import { useId, useState, type CSSProperties } from 'react'
import { SEAT_HUE } from './dominoes'
import { BID_STEP, money, type Auction } from './estates'
import { PieceIcon } from './Pieces'

const QUICK = [10, 50, 100]

/**
 * The property on the block: the top bid and who made it, who is still in, and, when it is your turn, how to raise or fold.
 * Keyed by the top bid by its parent, so the field starts afresh at the smallest legal raise each time.
 */
export function AuctionBlock({ auction, seats, name, cash, canAct, onBid, onFold }: {
  auction: Auction
  seats: string[]
  name: (seat: number) => string
  cash: number
  canAct: boolean
  onBid: (amount: number) => void
  onFold: () => void
}) {
  const low = auction.bid + BID_STEP
  const [draft, setDraft] = useState(String(low))
  const [problem, setProblem] = useState<string | null>(null)
  const id = useId()
  const submit = (e: React.FormEvent) => {
    e.preventDefault()
    const n = Number(draft)
    if (!Number.isInteger(n) || n % BID_STEP !== 0 || n < low || n > cash) {
      setProblem(`Bid a multiple of ${money(BID_STEP)} from ${money(low)} to ${money(cash)}.`)
      return
    }
    setProblem(null)
    onBid(n)
  }
  return (
    <section className="ablock" aria-label="Auction">
      <p className="ab-title">On the block</p>
      <p className="ab-bid" aria-live="polite">
        {auction.leader >= 0 ? (
          <>
            <b key={auction.bid}>{money(auction.bid)}</b>
            <span>{name(auction.leader)}</span>
          </>
        ) : (
          <span className="none">No bids yet</span>
        )}
      </p>
      <ul className="ab-in" aria-label="Bidders">
        {seats.map((c, i) => (
          <li key={c} className={`${auction.in[i] ? '' : 'out'}${auction.turn === i && auction.in[i] ? ' act' : ''}`} style={{ '--seat': SEAT_HUE[c] } as CSSProperties}>
            <span className="swatch pc" aria-hidden="true"><PieceIcon seat={c} /></span>
            <span>{name(i)}{!auction.in[i] && <span className="sr"> has folded</span>}</span>
          </li>
        ))}
      </ul>
      {canAct && (
        <form className="ab-form" onSubmit={submit} noValidate>
          <div className="ab-quick" role="group" aria-label="Raise by">
            {QUICK.map((inc) => (
              <button key={inc} type="button" className="deal quiet" disabled={auction.bid + inc > cash} onClick={() => onBid(auction.bid + inc)}>+{money(inc)}</button>
            ))}
          </div>
          <label htmlFor={id}>Your bid</label>
          <div className="ab-field">
            <input id={id} inputMode="numeric" autoComplete="off" value={draft} aria-invalid={problem !== null} aria-describedby={problem ? `${id}-e` : undefined}
              onChange={(e) => { setDraft(e.target.value.replace(/[^\d]/g, '')); setProblem(null) }} />
            <button type="submit" className="deal roll">Bid</button>
          </div>
          {problem && <p id={`${id}-e`} className="error" role="alert">{problem}</p>}
          <button type="button" className="deal quiet" onClick={onFold}>Fold</button>
        </form>
      )}
    </section>
  )
}
